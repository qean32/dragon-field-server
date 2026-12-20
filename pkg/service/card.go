package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	"dfserver/gen/api/card"
	"dfserver/pkg/repository"
)

type CardServer struct {
	card.UnimplementedCardServiceServer
	repo repository.CardRepository
}

func NewCardServer(repo repository.CardRepository) *CardServer {
	return &CardServer{repo: repo}
}

func (s *CardServer) Create(ctx context.Context, req *card.CreateRequest) (*card.Card, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is nil")
	}

	out, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty card response")
	}
	return out, nil
}

func (s *CardServer) Get(ctx context.Context, req *card.GetRequest) (*card.Card, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Get(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		return nil, status.Error(codes.NotFound, "card not found")
	}
	return out, nil
}

func (s *CardServer) GetList(ctx context.Context, req *card.GetListRequest) (*card.GetListResponse, error) {
	if req == nil {
		req = &card.GetListRequest{}
	}

	out, err := s.repo.GetList(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty cards response")
	}
	return out, nil
}

func (s *CardServer) Update(ctx context.Context, req *card.UpdateRequest) (*card.Card, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Update(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty card response")
	}
	return out, nil
}

func (s *CardServer) Delete(ctx context.Context, req *card.DeleteRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Delete(ctx, req)
	if err != nil {
		return nil, cardError(err)
	}
	if out == nil {
		out = &emptypb.Empty{}
	}
	return out, nil
}

func cardError(err error) error {
	if err == nil {
		return nil
	}
	if st, ok := status.FromError(err); ok && st.Code() != codes.Unknown {
		return err
	}

	switch {
	case errors.Is(err, repository.ErrReqNil),
		errors.Is(err, repository.ErrRequired),
		errors.Is(err, repository.ErrInvalid),
		errors.Is(err, repository.ErrSelfRelated):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, repository.ErrNotFound),
		errors.Is(err, repository.ErrTagsNotFound),
		errors.Is(err, repository.ErrRelatedNotFound):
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
