package service

import (
	"context"
	"errors"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	user "dfserver/gen/api/user"
	authpkg "dfserver/pkg/auth"
	"dfserver/pkg/model"
	"dfserver/pkg/repository"
)

const maxNameLen = 255

type UserServer struct {
	user.UnimplementedUserServiceServer
	repo repository.UserRepository
}

func NewUserServer(repo repository.UserRepository) *UserServer {
	return &UserServer{repo: repo}
}

func (s *UserServer) Update(ctx context.Context, req *user.UpdateRequest) (*user.PublicUser, error) {
	userID, err := authpkg.UserIdFromContext(ctx)
	if err != nil {
		return nil, err
	}

	if req == nil {
		req = &user.UpdateRequest{}
	}

	if err := validateUpdate(req); err != nil {
		return nil, err
	}

	if req.Name == nil && req.Bio == nil {
		u, err := s.repo.Get(ctx, userID)
		if err != nil {
			return nil, mapUserError(err)
		}
		return userToPublicProto(u), nil
	}

	u, err := s.repo.Update(ctx, userID, req.Name, req.Bio)
	if err != nil {
		return nil, mapUserError(err)
	}
	return userToPublicProto(u), nil
}

func (s *UserServer) Get(ctx context.Context, req *user.GetRequest) (*user.PublicUser, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	u, err := s.repo.Get(ctx, int(req.GetId()))
	if err != nil {
		return nil, mapUserError(err)
	}
	return userToPublicProto(u), nil
}

func (s *UserServer) GetList(ctx context.Context, req *user.GetListRequest) (*user.GetListResponse, error) {
	if req == nil {
		req = &user.GetListRequest{}
	}

	rows, total, err := s.repo.GetList(ctx, req)
	if err != nil {
		return nil, mapUserError(err)
	}

	out := make([]*user.PublicUser, 0, len(rows))
	for i := range rows {
		out = append(out, userToPublicProto(&rows[i]))
	}

	return &user.GetListResponse{
		Data:  out,
		Total: int32(total),
	}, nil
}

func validateUpdate(req *user.UpdateRequest) error {
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return status.Error(codes.InvalidArgument, "name cannot be empty")
		}
		if len(name) > maxNameLen {
			return status.Errorf(codes.InvalidArgument, "name must be at most %d chars", maxNameLen)
		}
	}
	return nil
}

func mapUserError(err error) error {
	if err == nil {
		return nil
	}
	if st, ok := status.FromError(err); ok && st.Code() != codes.Unknown {
		return err
	}

	switch {
	case errors.Is(err, repository.ErrNotFound):
		return status.Error(codes.NotFound, "user not found")

	case errors.Is(err, repository.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, "email already taken")

	case errors.Is(err, repository.ErrRequired),
		errors.Is(err, repository.ErrReqNil),
		errors.Is(err, repository.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, repository.ErrUnauthorized):
		return status.Error(codes.Unauthenticated, err.Error())

	case errors.Is(err, repository.ErrForbidden):
		return status.Error(codes.PermissionDenied, err.Error())

	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")

	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func userToProto(m *model.User) *user.User {
	if m == nil {
		return nil
	}
	out := &user.User{
		Id:    int32(m.Id),
		Name:  m.Name,
		Email: m.Email,
		Bio:   m.Bio,
	}
	if m.Role != "" {
		out.Role = m.Role
	}
	return out
}

func userToPublicProto(m *model.User) *user.PublicUser {
	if m == nil {
		return nil
	}
	return &user.PublicUser{
		Id:   int32(m.Id),
		Name: m.Name,
		Bio:  m.Bio,
	}
}
