package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"dfserver/pkg/model"
)

const (
	defaultAccessTokenTTL = 15 * time.Minute
	jwtIssuer             = "dfserver"
	jwtLeeway             = 30 * time.Second
	minSecretLen          = 32
	refreshTokenBytes     = 32
)

type Claims struct {
	UserId int    `json:"user_id"`
	Id     int    `json:"id,omitempty"`
	Role   string `json:"role"`
	Name   string `json:"name"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret []byte
	ttl    time.Duration
	issuer string
	leeway time.Duration
}

type JWTManagerOption func(*JWTManager)

func WithIssuer(issuer string) JWTManagerOption {
	return func(m *JWTManager) {
		if issuer != "" {
			m.issuer = issuer
		}
	}
}

func WithLeeway(d time.Duration) JWTManagerOption {
	return func(m *JWTManager) {
		if d >= 0 {
			m.leeway = d
		}
	}
}

func NewJWTManager(secret []byte, ttl time.Duration, opts ...JWTManagerOption) (*JWTManager, error) {
	if len(secret) < minSecretLen {
		return nil, fmt.Errorf("jwt: secret must be at least %d bytes, got %d", minSecretLen, len(secret))
	}
	if ttl <= 0 {
		ttl = defaultAccessTokenTTL
	}
	m := &JWTManager{
		secret: append([]byte(nil), secret...),
		ttl:    ttl,
		issuer: jwtIssuer,
		leeway: jwtLeeway,
	}
	for _, opt := range opts {
		opt(m)
	}
	return m, nil
}

func (m *JWTManager) TTL() time.Duration { return m.ttl }

func (m *JWTManager) GenerateAccessToken(user *model.User) (string, error) {
	if user == nil || user.Id <= 0 {
		return "", errors.New("jwt: invalid user")
	}

	now := time.Now()
	claims := Claims{
		UserId: user.Id,
		Id:     user.Id,
		Role:   user.Role,
		Name:   user.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%d", user.Id),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

func (m *JWTManager) ParseToken(tokenStr string) (*Claims, error) {
	if tokenStr == "" {
		return nil, errors.New("jwt: empty token")
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(
		tokenStr,
		claims,
		func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("jwt: unexpected signing method: %v", t.Header["alg"])
			}
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(m.leeway),
	)
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	if err := validateClaims(claims); err != nil {
		return nil, err
	}
	return claims, nil
}

func validateClaims(c *Claims) error {
	if c.UserId <= 0 {
		return errors.New("jwt: invalid user_id in claims")
	}
	if c.Subject != "" && c.Subject != fmt.Sprintf("%d", c.UserId) {
		return errors.New("jwt: subject/user_id mismatch")
	}
	if c.Id != 0 && c.Id != c.UserId {
		return errors.New("jwt: id/user_id mismatch")
	}
	return nil
}

func GenerateRefreshToken() (string, error) {
	b := make([]byte, refreshTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("refresh token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
