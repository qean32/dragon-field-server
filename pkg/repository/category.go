package repository

import (
	"context"
	"errors"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	category "dfforge/gen/api/category"
	"dfforge/pkg/model"
)

type CategoryRepository interface {
	Create(ctx context.Context, req *category.CreateRequest) (*category.Category, error)
	Update(ctx context.Context, req *category.UpdateRequest) (*category.Category, error)
	Get(ctx context.Context, req *category.GetRequest) (*category.Category, error)
	GetList(ctx context.Context, req *category.GetListRequest) (*category.GetListResponse, error)
	Delete(ctx context.Context, req *category.DeleteRequest) (*emptypb.Empty, error)

	CreateSub(ctx context.Context, req *category.CreateSubRequest) (*category.SubCategory, error)
	UpdateSub(ctx context.Context, req *category.UpdateSubRequest) (*category.SubCategory, error)
	GetSub(ctx context.Context, req *category.GetSubRequest) (*category.SubCategory, error)
	DeleteSub(ctx context.Context, req *category.DeleteSubRequest) (*emptypb.Empty, error)
}

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

var _ CategoryRepository = (*categoryRepository)(nil)

func (r *categoryRepository) Create(ctx context.Context, req *category.CreateRequest) (*category.Category, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}

	m := &model.Category{Name: req.GetName()}

	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, AlreadyExistsf("category %q", req.GetName())
		}
		return nil, Wrap(err, "create category")
	}

	if err := r.db.WithContext(ctx).
		Preload("AttributePattern.Attributes").
		Preload("SubCategories").
		First(m, m.Id).Error; err != nil {
		return nil, Wrap(err, "reload category")
	}

	return categoryToProto(m), nil
}

func (r *categoryRepository) Update(ctx context.Context, req *category.UpdateRequest) (*category.Category, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}

	var m model.Category
	if err := r.db.WithContext(ctx).First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("category %d", req.GetId())
		}
		return nil, Wrap(err, "find category")
	}

	updates := map[string]any{
		"name": req.GetName(),
	}
	if req.AttributePatternId != nil {
		updates["attribute_pattern_id"] = *req.AttributePatternId
	}

	if err := r.db.WithContext(ctx).Model(&m).Updates(updates).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, AlreadyExistsf("category %q", req.GetName())
		}
		return nil, Wrap(err, "update category")
	}

	if err := r.db.WithContext(ctx).
		Preload("AttributePattern.Attributes").
		Preload("SubCategories").
		First(&m, m.Id).Error; err != nil {
		return nil, Wrap(err, "reload category")
	}

	return categoryToProto(&m), nil
}

func (r *categoryRepository) Get(ctx context.Context, req *category.GetRequest) (*category.Category, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	var m model.Category
	if err := r.db.WithContext(ctx).
		Preload("AttributePattern.Attributes").
		Preload("SubCategories").
		First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("category %d", req.GetId())
		}
		return nil, Wrap(err, "get category")
	}

	return categoryToProto(&m), nil
}

func (r *categoryRepository) GetList(ctx context.Context, req *category.GetListRequest) (*category.GetListResponse, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var rows []model.Category
	if err := r.db.WithContext(ctx).
		Preload("SubCategories").
		Preload("AttributePattern.Attributes").
		Order("id ASC").
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list categories")
	}

	out := make([]*category.Category, 0, len(rows))
	for i := range rows {
		out = append(out, categoryToProto(&rows[i]))
	}
	return &category.GetListResponse{Data: out}, nil
}

func (r *categoryRepository) Delete(ctx context.Context, req *category.DeleteRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	var cnt int64
	if err := r.db.WithContext(ctx).Model(&model.SubCategory{}).
		Where("category_id = ?", req.GetId()).
		Count(&cnt).Error; err != nil {
		return nil, Wrap(err, "check subcategories")
	}
	if cnt > 0 {
		return nil, ErrCategoryHasChildren
	}

	res := r.db.WithContext(ctx).Delete(&model.Category{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete category")
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("category %d", req.GetId())
	}
	return &emptypb.Empty{}, nil
}

func (r *categoryRepository) CreateSub(ctx context.Context, req *category.CreateSubRequest) (*category.SubCategory, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}
	if req.GetCategoryId() <= 0 {
		return nil, Requiredf("category_id")
	}

	var parent model.Category
	if err := r.db.WithContext(ctx).First(&parent, req.GetCategoryId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("category %d", req.GetCategoryId())
		}
		return nil, Wrap(err, "check category")
	}

	m := &model.SubCategory{
		Name:       req.GetName(),
		CategoryId: int(req.GetCategoryId()),
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, AlreadyExistsf("subcategory %q", req.GetName())
		}
		return nil, Wrap(err, "create subcategory")
	}

	return subCategoryToProto(m), nil
}

func (r *categoryRepository) UpdateSub(ctx context.Context, req *category.UpdateSubRequest) (*category.SubCategory, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}

	var m model.SubCategory
	if err := r.db.WithContext(ctx).First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("subcategory %d", req.GetId())
		}
		return nil, Wrap(err, "find subcategory")
	}

	if err := r.db.WithContext(ctx).Model(&m).Update("name", req.GetName()).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, AlreadyExistsf("subcategory %q", req.GetName())
		}
		return nil, Wrap(err, "update subcategory")
	}

	m.Name = req.GetName()
	return subCategoryToProto(&m), nil
}

func (r *categoryRepository) GetSub(ctx context.Context, req *category.GetSubRequest) (*category.SubCategory, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	var m model.SubCategory
	if err := r.db.WithContext(ctx).First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("subcategory %d", req.GetId())
		}
		return nil, Wrap(err, "get subcategory")
	}

	return subCategoryToProto(&m), nil
}

func (r *categoryRepository) DeleteSub(ctx context.Context, req *category.DeleteSubRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	var cnt int64
	if err := r.db.WithContext(ctx).Model(&model.Card{}).
		Where("sub_category_id = ?", req.GetId()).
		Count(&cnt).Error; err != nil {
		return nil, Wrap(err, "check cards")
	}
	if cnt > 0 {
		return nil, ErrSubCategoryInUse
	}

	res := r.db.WithContext(ctx).Delete(&model.SubCategory{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete subcategory")
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("subcategory %d", req.GetId())
	}
	return &emptypb.Empty{}, nil
}

func categoryToProto(m *model.Category) *category.Category {
	if m == nil {
		return nil
	}

	out := &category.Category{
		Id:   int32(m.Id),
		Name: m.Name,
	}

	if m.AttributePatternId != nil {
		v := int32(*m.AttributePatternId)
		out.AttributePatternId = &v
	}

	if m.AttributePattern != nil {
		out.AttributePattern = attributePatternToProto(m.AttributePattern)
	}

	if len(m.SubCategories) > 0 {
		out.SubCategories = make([]*category.SubCategory, 0, len(m.SubCategories))
		for i := range m.SubCategories {
			out.SubCategories = append(out.SubCategories, subCategoryToProto(&m.SubCategories[i]))
		}
	}
	return out
}

func subCategoryToProto(m *model.SubCategory) *category.SubCategory {
	if m == nil {
		return nil
	}
	return &category.SubCategory{
		Id:         int32(m.Id),
		Name:       m.Name,
		CategoryId: int32(m.CategoryId),
	}
}
