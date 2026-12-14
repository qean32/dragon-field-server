package auth

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ctxKey int

const (
	userIdKey ctxKey = iota + 1
	claimsKey
)

func WithUserID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, userIdKey, id)
}

func WithClaims(ctx context.Context, c *Claims) context.Context {
	return context.WithValue(ctx, claimsKey, c)
}

func ClaimsFromContext(ctx context.Context) (*Claims, error) {
	if ctx == nil {
		return nil, status.Error(codes.Unauthenticated, "no claims in context")
	}
	c, ok := ctx.Value(claimsKey).(*Claims)
	if !ok || c == nil {
		return nil, status.Error(codes.Unauthenticated, "no claims in context")
	}
	return c, nil
}

func UserIdFromContext(ctx context.Context) (int, error) {
	if ctx == nil {
		return 0, status.Error(codes.Unauthenticated, "no user in context")
	}
	v := ctx.Value(userIdKey)
	if v == nil {
		return 0, status.Error(codes.Unauthenticated, "no user in context")
	}
	id, ok := v.(int)
	if !ok || id <= 0 {
		return 0, status.Error(codes.Unauthenticated, "invalid user in context")
	}
	return id, nil
}
