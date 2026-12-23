package repository

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"

	complited "dfserver/gen/api/complited"
	"dfserver/pkg/model"
)

type ComplitedRepository interface {
	Create(context.Context, *complited.CreateRequest) (*complited.ComplitedAttributePattern, error)
	Get(context.Context, *complited.GetRequest) (*complited.ComplitedAttributePattern, error)
	GetList(context.Context, *complited.GetListRequest) (*complited.GetListResponse, error)
	Update(context.Context, *complited.UpdateRequest) (*complited.ComplitedAttributePattern, error)
	Delete(context.Context, *complited.DeleteRequest) (*emptypb.Empty, error)
}

type complitedRepository struct {
	db  *gorm.DB
	log *slog.Logger
}

type ComplitedRepositoryOption func(*complitedRepository)

func WithComplitedLogger(l *slog.Logger) ComplitedRepositoryOption {
	return func(r *complitedRepository) {
		if l != nil {
			r.log = l
		}
	}
}

func NewComplitedRepository(db *gorm.DB, opts ...ComplitedRepositoryOption) ComplitedRepository {
	r := &complitedRepository{
		db:  db,
		log: slog.Default(),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

var _ ComplitedRepository = (*complitedRepository)(nil)

const (
	defaultComplitedTake = 20
	maxComplitedTake     = 100
)

func (r *complitedRepository) Create(ctx context.Context, req *complited.CreateRequest) (*complited.ComplitedAttributePattern, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if req.GetAttributePatternId() <= 0 {
		return nil, Requiredf("attribute_pattern_id")
	}
	if a := req.GetAttributes(); a != "" && !json.Valid([]byte(a)) {
		return nil, Invalidf("attributes: invalid json")
	}

	var pattern model.AttributePattern
	if err := r.db.WithContext(ctx).First(&pattern, req.GetAttributePatternId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("attribute pattern %d", req.GetAttributePatternId())
		}
		return nil, Wrap(err, "load attribute pattern %d", req.GetAttributePatternId())
	}

	m := &model.ComplitedAttributePattern{
		AttributePatternId: int(req.GetAttributePatternId()),
		Attributes:         req.GetAttributes(),
	}

	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, Wrap(err, "create complited attribute pattern")
	}

	return r.reload(ctx, m.Id)
}

func (r *complitedRepository) Get(ctx context.Context, req *complited.GetRequest) (*complited.ComplitedAttributePattern, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	var m model.ComplitedAttributePattern
	err := r.preload(r.db.WithContext(ctx)).
		First(&m, req.GetId()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFoundf("complited attribute pattern %d", req.GetId())
	}
	if err != nil {
		return nil, Wrap(err, "get complited attribute pattern %d", req.GetId())
	}

	return complitedToProto(&m), nil
}

func (r *complitedRepository) GetList(ctx context.Context, req *complited.GetListRequest) (*complited.GetListResponse, error) {
	if req == nil {
		return nil, ErrReqNil
	}

	skip := int(req.GetSkip())
	if skip < 0 {
		skip = 0
	}
	take := int(req.GetTake())
	if take <= 0 {
		take = defaultComplitedTake
	}
	if take > maxComplitedTake {
		take = maxComplitedTake
	}

	applyFilters := func(q *gorm.DB) *gorm.DB {
		if req.AttributePatternId != nil {
			q = q.Where("attribute_pattern_id = ?", req.GetAttributePatternId())
		}
		if req.Search != nil && req.GetSearch() != "" {
			like := "%" + req.GetSearch() + "%"
			q = q.Where("attributes ILIKE ?", like)
		}
		return q
	}

	countQ := applyFilters(r.db.WithContext(ctx).Model(&model.ComplitedAttributePattern{}))
	var total int64
	if err := countQ.Count(&total).Error; err != nil {
		return nil, Wrap(err, "count complited attribute patterns")
	}

	listQ := applyFilters(r.db.WithContext(ctx).Model(&model.ComplitedAttributePattern{}))

	var rows []model.ComplitedAttributePattern
	if err := r.preload(listQ).
		Order("id DESC").
		Offset(skip).
		Limit(take).
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list complited attribute patterns")
	}

	out := make([]*complited.ComplitedAttributePattern, 0, len(rows))
	for i := range rows {
		out = append(out, complitedToProto(&rows[i]))
	}

	return &complited.GetListResponse{
		Data:  out,
		Total: int32(total),
	}, nil
}

func (r *complitedRepository) Update(ctx context.Context, req *complited.UpdateRequest) (*complited.ComplitedAttributePattern, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if a := req.GetAttributes(); a != "" && !json.Valid([]byte(a)) {
		return nil, Invalidf("attributes: invalid json")
	}

	var current model.ComplitedAttributePattern
	if err := r.db.WithContext(ctx).First(&current, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("complited attribute pattern %d", req.GetId())
		}
		return nil, Wrap(err, "load complited attribute pattern %d", req.GetId())
	}

	updates := map[string]any{}

	if req.AttributePatternId != nil {
		if req.GetAttributePatternId() <= 0 {
			return nil, Requiredf("attribute_pattern_id")
		}
		var pattern model.AttributePattern
		if err := r.db.WithContext(ctx).First(&pattern, req.GetAttributePatternId()).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, NotFoundf("attribute pattern %d", req.GetAttributePatternId())
			}
			return nil, Wrap(err, "load attribute pattern %d", req.GetAttributePatternId())
		}
		updates["attribute_pattern_id"] = int(req.GetAttributePatternId())
	}
	if req.Attributes != nil {
		updates["attributes"] = req.GetAttributes()
	}

	if len(updates) > 0 {
		if err := r.db.WithContext(ctx).
			Model(&model.ComplitedAttributePattern{}).
			Where("id = ?", req.GetId()).
			Updates(updates).Error; err != nil {
			return nil, Wrap(err, "update complited attribute pattern %d", req.GetId())
		}
	}

	return r.reload(ctx, int(req.GetId()))
}

func (r *complitedRepository) Delete(ctx context.Context, req *complited.DeleteRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	res := r.db.WithContext(ctx).Delete(&model.ComplitedAttributePattern{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete complited attribute pattern %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("complited attribute pattern %d", req.GetId())
	}

	return &emptypb.Empty{}, nil
}

func (r *complitedRepository) preload(q *gorm.DB) *gorm.DB {
	return q.
		Preload("AttributePattern").
		Preload("AttributePattern.Attributes")
}

func (r *complitedRepository) reload(ctx context.Context, id int) (*complited.ComplitedAttributePattern, error) {
	var m model.ComplitedAttributePattern
	if err := r.preload(r.db.WithContext(ctx)).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("complited attribute pattern %d", id)
		}
		return nil, Wrap(err, "reload complited attribute pattern %d", id)
	}
	return complitedToProto(&m), nil
}

func complitedToProto(m *model.ComplitedAttributePattern) *complited.ComplitedAttributePattern {
	if m == nil {
		return nil
	}
	out := &complited.ComplitedAttributePattern{
		Id:                 int32(m.Id),
		AttributePatternId: int32(m.AttributePatternId),
		Attributes:         m.Attributes,
	}
	if m.AttributePattern != nil {
		out.AttributePattern = attributePatternToProto(m.AttributePattern)
	}
	if !m.CreatedAt.IsZero() {
		out.CreatedAt = timestamppb.New(m.CreatedAt)
	}
	if !m.UpdatedAt.IsZero() {
		out.UpdatedAt = timestamppb.New(m.UpdatedAt)
	}
	return out
}
