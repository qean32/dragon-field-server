package repository

import (
	"context"
	"errors"
	"strings"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	attribute "dfserver/gen/api/attribute"
	"dfserver/pkg/model"
)

type AttributeRepository interface {
	Create(context.Context, *attribute.CreateRequest) (*attribute.Attribute, error)
	Get(context.Context, *attribute.GetRequest) (*attribute.Attribute, error)
	GetList(context.Context, *attribute.GetListRequest) (*attribute.GetListResponse, error)
	Update(context.Context, *attribute.UpdateRequest) (*attribute.Attribute, error)
	Delete(context.Context, *attribute.DeleteRequest) (*emptypb.Empty, error)

	CreatePattern(context.Context, *attribute.CreatePatternRequest) (*attribute.AttributePattern, error)
	GetPattern(context.Context, *attribute.GetPatternRequest) (*attribute.AttributePattern, error)
	GetPatternList(context.Context, *attribute.GetPatternListRequest) (*attribute.GetPatternListResponse, error)
	UpdatePattern(context.Context, *attribute.UpdatePatternRequest) (*attribute.AttributePattern, error)
	DeletePattern(context.Context, *attribute.DeletePatternRequest) (*emptypb.Empty, error)
}

type attributeRepository struct {
	db *gorm.DB
}

func NewAttributeRepository(db *gorm.DB) AttributeRepository {
	return &attributeRepository{db: db}
}

var _ AttributeRepository = (*attributeRepository)(nil)

const (
	attrDefaultTake = 20
	attrMaxTake     = 100
)

func clampAttrTake(take int32) int {
	t := int(take)
	if t <= 0 {
		return attrDefaultTake
	}
	if t > attrMaxTake {
		return attrMaxTake
	}
	return t
}

func (r *attributeRepository) Create(ctx context.Context, req *attribute.CreateRequest) (*attribute.Attribute, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}
	if req.GetFormulaName() == "" {
		return nil, Requiredf("formula_name")
	}

	m := &model.Attribute{
		Name:        req.GetName(),
		FormulaName: req.GetFormulaName(),
		Description: req.GetDescription(),
		Formula:     req.GetFormula(),
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, AlreadyExistsf("attribute %q", req.GetName())
		}
		return nil, Wrap(err, "create attribute")
	}
	return attributeToProto(m), nil
}

func (r *attributeRepository) Get(ctx context.Context, req *attribute.GetRequest) (*attribute.Attribute, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var m model.Attribute
	if err := r.db.WithContext(ctx).First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("attribute %d", req.GetId())
		}
		return nil, Wrap(err, "get attribute %d", req.GetId())
	}
	return attributeToProto(&m), nil
}

func (r *attributeRepository) GetList(ctx context.Context, req *attribute.GetListRequest) (*attribute.GetListResponse, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	skip := int(req.GetSkip())
	if skip < 0 {
		skip = 0
	}
	take := clampAttrTake(req.GetTake())

	base := func(q *gorm.DB) *gorm.DB {
		if search := strings.TrimSpace(req.GetSearch()); search != "" {
			like := "%" + strings.ToLower(search) + "%"
			q = q.Where("LOWER(COALESCE(name, '')) LIKE ? OR LOWER(COALESCE(formula_name, '')) LIKE ?", like, like)
		}
		return q
	}

	var total int64
	if err := base(r.db.WithContext(ctx).Model(&model.Attribute{})).Count(&total).Error; err != nil {
		return nil, Wrap(err, "count attributes")
	}

	var rows []model.Attribute
	if err := base(r.db.WithContext(ctx).Model(&model.Attribute{})).
		Order("id DESC").
		Offset(skip).
		Limit(take).
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list attributes")
	}

	out := make([]*attribute.Attribute, 0, len(rows))
	for i := range rows {
		out = append(out, attributeToProto(&rows[i]))
	}
	return &attribute.GetListResponse{Data: out, Total: int32(total)}, nil
}

func (r *attributeRepository) Update(ctx context.Context, req *attribute.UpdateRequest) (*attribute.Attribute, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = req.GetName()
	}
	if req.FormulaName != nil {
		updates["formula_name"] = req.GetFormulaName()
	}
	if req.Description != nil {
		updates["description"] = req.GetDescription()
	}
	if req.Formula != nil {
		updates["formula"] = req.GetFormula()
	}

	if len(updates) > 0 {
		if err := r.db.WithContext(ctx).
			Model(&model.Attribute{}).
			Where("id = ?", req.GetId()).
			Updates(updates).Error; err != nil {
			return nil, Wrap(err, "update attribute %d", req.GetId())
		}
	}

	var m model.Attribute
	if err := r.db.WithContext(ctx).First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("attribute %d", req.GetId())
		}
		return nil, Wrap(err, "reload attribute %d", req.GetId())
	}
	return attributeToProto(&m), nil
}

func (r *attributeRepository) Delete(ctx context.Context, req *attribute.DeleteRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	res := r.db.WithContext(ctx).Delete(&model.Attribute{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete attribute %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("attribute %d", req.GetId())
	}
	return &emptypb.Empty{}, nil
}

func (r *attributeRepository) CreatePattern(ctx context.Context, req *attribute.CreatePatternRequest) (*attribute.AttributePattern, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}

	attrIDs := dedupInt32(req.GetAttributeIds())

	var created *model.AttributePattern
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m := &model.AttributePattern{Name: req.GetName()}
		if err := tx.Create(m).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return AlreadyExistsf("attribute pattern %q", req.GetName())
			}
			return Wrap(err, "create attribute pattern")
		}

		if len(attrIDs) > 0 {
			var attrs []model.Attribute
			if err := tx.Find(&attrs, attrIDs).Error; err != nil {
				return Wrap(err, "load attributes")
			}
			if len(attrs) != len(attrIDs) {
				return ErrTagsNotFound
			}
			if err := tx.Model(&model.AttributePattern{IdType: model.IdType{Id: m.Id}}).
				Association("Attributes").Replace(attrs); err != nil {
				return Wrap(err, "replace attributes")
			}
		}
		created = m
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetPattern(ctx, &attribute.GetPatternRequest{Id: int32(created.Id)})
}

func (r *attributeRepository) GetPattern(ctx context.Context, req *attribute.GetPatternRequest) (*attribute.AttributePattern, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var m model.AttributePattern
	if err := r.db.WithContext(ctx).
		Preload("Attributes").
		First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("attribute pattern %d", req.GetId())
		}
		return nil, Wrap(err, "get attribute pattern %d", req.GetId())
	}
	return attributePatternToProto(&m), nil
}

func (r *attributeRepository) GetPatternList(ctx context.Context, req *attribute.GetPatternListRequest) (*attribute.GetPatternListResponse, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	skip := int(req.GetSkip())
	if skip < 0 {
		skip = 0
	}
	take := clampAttrTake(req.GetTake())

	base := func(q *gorm.DB) *gorm.DB {
		if search := strings.TrimSpace(req.GetSearch()); search != "" {
			like := "%" + strings.ToLower(search) + "%"
			q = q.Where("LOWER(COALESCE(name, '')) LIKE ?", like)
		}
		return q
	}

	var total int64
	if err := base(r.db.WithContext(ctx).Model(&model.AttributePattern{})).Count(&total).Error; err != nil {
		return nil, Wrap(err, "count attribute patterns")
	}

	var rows []model.AttributePattern
	if err := base(r.db.WithContext(ctx).Model(&model.AttributePattern{})).
		Preload("Attributes").
		Order("id DESC").
		Offset(skip).
		Limit(take).
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list attribute patterns")
	}

	out := make([]*attribute.AttributePattern, 0, len(rows))
	for i := range rows {
		out = append(out, attributePatternToProto(&rows[i]))
	}
	return &attribute.GetPatternListResponse{Data: out, Total: int32(total)}, nil
}

func (r *attributeRepository) UpdatePattern(ctx context.Context, req *attribute.UpdatePatternRequest) (*attribute.AttributePattern, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	attrIDs := dedupInt32(req.GetAttributeIds())

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{}
		if req.Name != nil {
			updates["name"] = req.GetName()
		}
		if len(updates) > 0 {
			if err := tx.Model(&model.AttributePattern{}).
				Where("id = ?", req.GetId()).
				Updates(updates).Error; err != nil {
				return Wrap(err, "update attribute pattern %d", req.GetId())
			}
		}

		if len(attrIDs) > 0 {
			var attrs []model.Attribute
			if err := tx.Find(&attrs, attrIDs).Error; err != nil {
				return Wrap(err, "load attributes")
			}
			if len(attrs) != len(attrIDs) {
				return ErrTagsNotFound
			}
			if err := tx.Model(&model.AttributePattern{IdType: model.IdType{Id: int(req.GetId())}}).
				Association("Attributes").Replace(attrs); err != nil {
				return Wrap(err, "replace attributes")
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetPattern(ctx, &attribute.GetPatternRequest{Id: req.GetId()})
}

func (r *attributeRepository) DeletePattern(ctx context.Context, req *attribute.DeletePatternRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	res := r.db.WithContext(ctx).Delete(&model.AttributePattern{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete attribute pattern %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("attribute pattern %d", req.GetId())
	}
	return &emptypb.Empty{}, nil
}

func attributeToProto(m *model.Attribute) *attribute.Attribute {
	if m == nil {
		return nil
	}
	return &attribute.Attribute{
		Id:          int32(m.Id),
		Name:        m.Name,
		FormulaName: m.FormulaName,
		Description: m.Description,
		Formula:     m.Formula,
	}
}

func attributePatternToProto(m *model.AttributePattern) *attribute.AttributePattern {
	if m == nil {
		return nil
	}
	out := &attribute.AttributePattern{
		Id:   int32(m.Id),
		Name: m.Name,
	}
	for i := range m.Attributes {
		out.Attributes = append(out.Attributes, attributeToProto(&m.Attributes[i]))
	}
	return out
}
