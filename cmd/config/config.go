package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr            string
	Debug           bool
	ShutdownTimeout time.Duration
	MaxPageSize     int
	StorageDir      string
	StorageBaseURL  string
	JWTSecret       string
	AccessTokenTTL  time.Duration
	HTTPAddr        string
	Environment     string
}

const (
	minJWTSecretLen  = 32
	defaultJWTSecret = "dev-only-secret-change-me-in-production-32b"
	envDevelopment   = "development"
	envProduction    = "production"
)

func Load() (Config, error) {
	env := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	if env == "" {
		env = envDevelopment
	}

	addr := getenvDefault("GRPC_ADDR", ":50051")
	httpAddr := getenvDefault("HTTP_ADDR", ":8080")
	debug := os.Getenv("GRPC_DEBUG") == "1"

	shutdownTimeout := 10 * time.Second
	if v := os.Getenv("GRPC_SHUTDOWN_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			shutdownTimeout = d
		} else if n, err := strconv.Atoi(v); err == nil && n > 0 {
			shutdownTimeout = time.Duration(n) * time.Second
		}
	}

	maxPageSize := 100
	if v := os.Getenv("GRPC_MAX_PAGE_SIZE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxPageSize = n
		}
	}

	storageDir := getenvDefault("STORAGE_DIR", "./uploads")
	storageBaseURL := getenvDefault("STORAGE_BASE_URL", "/uploads")

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		if env == envProduction {
			return Config{}, errors.New("config: JWT_SECRET is required in production")
		}
		jwtSecret = defaultJWTSecret
	}

	accessTTL := 365 * 24 * time.Hour
	if v := os.Getenv("JWT_ACCESS_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			accessTTL = d
		}
	}

	return Config{
		Addr:            addr,
		Debug:           debug,
		ShutdownTimeout: shutdownTimeout,
		MaxPageSize:     maxPageSize,
		StorageDir:      storageDir,
		StorageBaseURL:  storageBaseURL,
		JWTSecret:       jwtSecret,
		AccessTokenTTL:  accessTTL,
		HTTPAddr:        httpAddr,
		Environment:     env,
	}, nil
}

func (c Config) Validate() error {
	if len(c.JWTSecret) < minJWTSecretLen {
		return fmt.Errorf("config: JWT_SECRET must be at least %d bytes", minJWTSecretLen)
	}
	if c.Environment == envProduction && c.JWTSecret == defaultJWTSecret {
		return errors.New("config: JWT_SECRET must be overridden in production")
	}
	if err := validateAddr("GRPC_ADDR", c.Addr); err != nil {
		return err
	}
	if err := validateAddr("HTTP_ADDR", c.HTTPAddr); err != nil {
		return err
	}
	if c.StorageDir == "" {
		return errors.New("config: STORAGE_DIR is empty")
	}
	if c.ShutdownTimeout <= 0 {
		return errors.New("config: SHUTDOWN_TIMEOUT must be positive")
	}
	if c.MaxPageSize <= 0 {
		return errors.New("config: MAX_PAGE_SIZE must be positive")
	}
	if c.AccessTokenTTL <= 0 {
		return errors.New("config: JWT_ACCESS_TTL must be positive")
	}
	return nil
}

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func validateAddr(name, addr string) error {
	if addr == "" {
		return fmt.Errorf("config: %s is empty", name)
	}
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return fmt.Errorf("config: %s: invalid address %q: %w", name, addr, err)
	}
	return nil
}
