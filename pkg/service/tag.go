package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	tag "dfserver/gen/api/tag"
	"dfserver/pkg/repository"
)

type TagServer struct {
	tag.UnimplementedTagServiceServer
	repo repository.TagRepository
}

func NewTagServer(repo repository.TagRepository) *TagServer {
	return &TagServer{repo: repo}
}

func (s *TagServer) Create(ctx context.Context, req *tag.CreateRequest) (*tag.Tag, error) {
	if req == nil || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}

	out, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, mapTagError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty tag response")
	}
	return out, nil
}

func (s *TagServer) GetList(ctx context.Context, req *tag.GetListRequest) (*tag.GetListResponse, error) {
	if req == nil {
		req = &tag.GetListRequest{}
	}

	out, err := s.repo.GetList(ctx, req)
	if err != nil {
		return nil, mapTagError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty tags response")
	}
	return out, nil
}

func (s *TagServer) Delete(ctx context.Context, req *tag.DeleteRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Delete(ctx, req)
	if err != nil {
		return nil, mapTagError(err)
	}
	if out == nil {
		out = &emptypb.Empty{}
	}
	return out, nil
}

func mapTagError(err error) error {
	if err == nil {
		return nil
	}
	if st, ok := status.FromError(err); ok && st.Code() != codes.Unknown {
		return err
	}

	switch {
	case errors.Is(err, repository.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, repository.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())

	case errors.Is(err, repository.ErrReqNil),
		errors.Is(err, repository.ErrRequired),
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
