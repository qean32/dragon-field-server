package auth

import (
	"context"
	"log/slog"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"dfforge/gen/api/attribute"
	authpb "dfforge/gen/api/auth"
	"dfforge/gen/api/card"
	"dfforge/gen/api/category"
	"dfforge/gen/api/complited"
	"dfforge/gen/api/tag"
	"dfforge/gen/api/user"
)

var publicMethods = map[string]struct{}{
	authpb.AuthService_Auth_FullMethodName:           {},
	authpb.AuthService_Registration_FullMethodName:   {},
	authpb.AuthService_ChangePassword_FullMethodName: {},
	authpb.AuthService_ResetPassword_FullMethodName:  {},

	complited.ComplitedService_GetList_FullMethodName: {},
	complited.ComplitedService_Get_FullMethodName:     {},

	user.UserService_GetList_FullMethodName: {},
	user.UserService_Get_FullMethodName:     {},

	category.CategoryService_GetList_FullMethodName: {},
	category.CategoryService_GetSub_FullMethodName:  {},
	category.CategoryService_Get_FullMethodName:     {},

	tag.TagService_GetList_FullMethodName: {},

	card.CardService_Get_FullMethodName:     {},
	card.CardService_GetList_FullMethodName: {},

	attribute.AttributeService_GetList_FullMethodName:        {},
	attribute.AttributeService_Get_FullMethodName:            {},
	attribute.AttributeService_GetPatternList_FullMethodName: {},
	attribute.AttributeService_GetPattern_FullMethodName:     {},

	"/grpc.health.v1.Health/Check": {},
	"/grpc.health.v1.Health/Watch": {},
}

func isPublic(method string) bool {
	_, ok := publicMethods[method]
	return ok
}

const bearerPrefix = "bearer "

func extractToken(md metadata.MD) (string, error) {
	vals := md.Get("authorization")
	if len(vals) == 0 {
		return "", status.Error(codes.Unauthenticated, "missing token")
	}
	raw := vals[0]
	if len(raw) <= len(bearerPrefix) || !strings.EqualFold(raw[:len(bearerPrefix)], bearerPrefix) {
		return "", status.Error(codes.Unauthenticated, "invalid authorization header")
	}
	tok := strings.TrimSpace(raw[len(bearerPrefix):])
	if tok == "" {
		return "", status.Error(codes.Unauthenticated, "invalid authorization header")
	}
	return tok, nil
}

func authContext(ctx context.Context, jwt *JWTManager, log *slog.Logger, method string) (context.Context, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}
	tokenStr, err := extractToken(md)
	if err != nil {
		return nil, err
	}
	claims, err := jwt.ParseToken(tokenStr)
	if err != nil {
		log.Warn("auth: token parse failed", "error", err, "method", method)
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}
	ctx = WithUserID(ctx, claims.UserId)
	ctx = WithClaims(ctx, claims)
	return ctx, nil
}

func UnaryAuthInterceptor(jwt *JWTManager, log *slog.Logger) grpc.UnaryServerInterceptor {
	if log == nil {
		log = slog.Default()
	}
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		if isPublic(info.FullMethod) {
			return handler(ctx, req)
		}
		ctx, err := authContext(ctx, jwt, log, info.FullMethod)
		if err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

func StreamAuthInterceptor(jwt *JWTManager, log *slog.Logger) grpc.StreamServerInterceptor {
	if log == nil {
		log = slog.Default()
	}
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		if isPublic(info.FullMethod) {
			return handler(srv, ss)
		}
		ctx, err := authContext(ss.Context(), jwt, log, info.FullMethod)
		if err != nil {
			return err
		}
		return handler(srv, &wrappedStream{ServerStream: ss, ctx: ctx})
	}
}

type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context { return w.ctx }
