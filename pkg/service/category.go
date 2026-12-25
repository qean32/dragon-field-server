package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	category "dfforge/gen/api/category"
	"dfforge/pkg/repository"
)

type CategoryServer struct {
	category.UnimplementedCategoryServiceServer
	repo repository.CategoryRepository
}

func NewCategoryServer(repo repository.CategoryRepository) *CategoryServer {
	return &CategoryServer{repo: repo}
}

func (s *CategoryServer) Create(ctx context.Context, req *category.CreateRequest) (*category.Category, error) {
	if req == nil || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}

	out, err := s.repo.Create(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty category response")
	}
	return out, nil
}

func (s *CategoryServer) Update(ctx context.Context, req *category.UpdateRequest) (*category.Category, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}

	out, err := s.repo.Update(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty category response")
	}
	return out, nil
}

func (s *CategoryServer) Get(ctx context.Context, req *category.GetRequest) (*category.Category, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Get(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty category response")
	}
	return out, nil
}

func (s *CategoryServer) GetList(ctx context.Context, req *category.GetListRequest) (*category.GetListResponse, error) {
	if req == nil {
		req = &category.GetListRequest{}
	}

	out, err := s.repo.GetList(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty categories response")
	}
	return out, nil
}

func (s *CategoryServer) Delete(ctx context.Context, req *category.DeleteRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.Delete(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	if out == nil {
		out = &emptypb.Empty{}
	}
	return out, nil
}

func (s *CategoryServer) CreateSub(ctx context.Context, req *category.CreateSubRequest) (*category.SubCategory, error) {
	if req == nil || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}
	if req.GetCategoryId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "category_id required")
	}

	out, err := s.repo.CreateSub(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty subcategory response")
	}
	return out, nil
}

func (s *CategoryServer) UpdateSub(ctx context.Context, req *category.UpdateSubRequest) (*category.SubCategory, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}

	out, err := s.repo.UpdateSub(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty subcategory response")
	}
	return out, nil
}

func (s *CategoryServer) GetSub(ctx context.Context, req *category.GetSubRequest) (*category.SubCategory, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.GetSub(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty subcategory response")
	}
	return out, nil
}

func (s *CategoryServer) DeleteSub(ctx context.Context, req *category.DeleteSubRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.DeleteSub(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	if out == nil {
		out = &emptypb.Empty{}
	}
	return out, nil
}

func mapCategoryError(err error) error {
	if err == nil {
		return nil
	}
	if st, ok := status.FromError(err); ok && st.Code() != codes.Unknown {
		return err
	}

	switch {
	case errors.Is(err, repository.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, repository.ErrCategoryHasChildren):
		return status.Error(codes.FailedPrecondition, "category has subcategories")

	case errors.Is(err, repository.ErrSubCategoryInUse):
		return status.Error(codes.FailedPrecondition, "subcategory is in use")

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
