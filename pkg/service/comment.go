package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	comment "dfserver/gen/api/comment"
	"dfserver/pkg/repository"
)

type CommentServer struct {
	comment.UnimplementedCommentServiceServer
	repo repository.CommentRepository
}

func NewCommentServer(repo repository.CommentRepository) *CommentServer {
	return &CommentServer{repo: repo}
}

func (s *CommentServer) Create(ctx context.Context, req *comment.CreateRequest) (*comment.Comment, error) {
	if req == nil || req.GetCardId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "card_id required")
	}

	out, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, commentError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty comment response")
	}
	return out, nil
}

func (s *CommentServer) Delete(ctx context.Context, req *comment.DeleteRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Delete(ctx, req)
	if err != nil {
		return nil, commentError(err)
	}
	if out == nil {
		out = &emptypb.Empty{}
	}
	return out, nil
}

func commentError(err error) error {
	if err == nil {
		return nil
	}
	if st, ok := status.FromError(err); ok && st.Code() != codes.Unknown {
		return err
	}

	switch {
	case errors.Is(err, repository.ErrReqNil),
		errors.Is(err, repository.ErrRequired),
		errors.Is(err, repository.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, repository.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, repository.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())

	case errors.Is(err, repository.ErrUnauthorized):
		return status.Error(codes.Unauthenticated, err.Error())

	case errors.Is(err, repository.ErrForbidden):
		return status.Error(codes.PermissionDenied, err.Error())

	case errors.Is(err, repository.ErrFileStorageNotConfigured):
		return status.Error(codes.FailedPrecondition, err.Error())

	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")

	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")

	default:
		return status.Error(codes.Internal, "internal error")
	}
}
