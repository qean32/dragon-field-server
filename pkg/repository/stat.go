package repository

import (
	"context"
	"errors"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	stat "dfserver/gen/api/stat"
	"dfserver/pkg/model"
)

type StatRepository interface {
	CreateStat(ctx context.Context, req *stat.CreateStatRequest) (*stat.Stat, error)
	GetStat(ctx context.Context, req *stat.GetStatRequest) (*stat.Stat, error)
	GetStats(ctx context.Context, req *stat.GetStatsRequest) (*stat.GetStatsResponse, error)
	UpdateStat(ctx context.Context, req *stat.UpdateStatRequest) (*stat.Stat, error)
	DeleteStat(ctx context.Context, req *stat.DeleteStatRequest) (*emptypb.Empty, error)

	CreateStatKit(ctx context.Context, req *stat.CreateStatKitRequest) (*stat.StatKit, error)
	GetStatKit(ctx context.Context, req *stat.GetStatKitRequest) (*stat.StatKit, error)
	GetStatKits(ctx context.Context, req *stat.GetStatKitsRequest) (*stat.GetStatKitsResponse, error)
	UpdateStatKit(ctx context.Context, req *stat.UpdateStatKitRequest) (*stat.StatKit, error)
	DeleteStatKit(ctx context.Context, req *stat.DeleteStatKitRequest) (*emptypb.Empty, error)
}

type statRepository struct {
	db *gorm.DB
}

func NewStatRepository(db *gorm.DB) StatRepository {
	return &statRepository{db: db}
}

var _ StatRepository = (*statRepository)(nil)

const (
	statDefaultTake = 20
	statMaxTake     = 100
)

func clampTake(take int32) int {
	t := int(take)
	if t <= 0 {
		return statDefaultTake
	}
	if t > statMaxTake {
		return statMaxTake
	}
	return t
}

func (r *statRepository) CreateStat(ctx context.Context, req *stat.CreateStatRequest) (*stat.Stat, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}

	m := &model.Stat{
		Name:        req.GetName(),
		Description: req.GetDescription(),
		Formula:     req.GetFormula(),
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, AlreadyExistsf("stat %q", req.GetName())
		}
		return nil, Wrap(err, "create stat")
	}
	return statToProto(m), nil
}

func (r *statRepository) GetStat(ctx context.Context, req *stat.GetStatRequest) (*stat.Stat, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	var m model.Stat
	if err := r.db.WithContext(ctx).First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("stat %d", req.GetId())
		}
		return nil, Wrap(err, "get stat %d", req.GetId())
	}
	return statToProto(&m), nil
}

func (r *statRepository) GetStats(ctx context.Context, req *stat.GetStatsRequest) (*stat.GetStatsResponse, error) {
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
	take := clampTake(req.GetTake())

	base := func(q *gorm.DB) *gorm.DB {
		if req.Search != nil && req.GetSearch() != "" {
			like := "%" + req.GetSearch() + "%"
			q = q.Where("name ILIKE ? OR description ILIKE ? OR formula ILIKE ?", like, like, like)
		}
		return q
	}

	var total int64
	if err := base(r.db.WithContext(ctx).Model(&model.Stat{})).Count(&total).Error; err != nil {
		return nil, Wrap(err, "count stats")
	}

	var rows []model.Stat
	if err := base(r.db.WithContext(ctx).Model(&model.Stat{})).
		Order("id DESC").
		Offset(skip).
		Limit(take).
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list stats")
	}

	out := make([]*stat.Stat, 0, len(rows))
	for i := range rows {
		out = append(out, statToProto(&rows[i]))
	}
	return &stat.GetStatsResponse{Data: out, Total: int32(total)}, nil
}

func (r *statRepository) UpdateStat(ctx context.Context, req *stat.UpdateStatRequest) (*stat.Stat, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = req.GetName()
	}
	if req.Description != nil {
		updates["description"] = req.GetDescription()
	}
	if req.Formula != nil {
		updates["formula"] = req.GetFormula()
	}

	if len(updates) > 0 {
		res := r.db.WithContext(ctx).
			Model(&model.Stat{}).
			Where("id = ?", req.GetId()).
			Updates(updates)
		if res.Error != nil {
			return nil, Wrap(res.Error, "update stat %d", req.GetId())
		}
	}

	var m model.Stat
	if err := r.db.WithContext(ctx).First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("stat %d", req.GetId())
		}
		return nil, Wrap(err, "reload stat %d", req.GetId())
	}
	return statToProto(&m), nil
}

func (r *statRepository) DeleteStat(ctx context.Context, req *stat.DeleteStatRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	res := r.db.WithContext(ctx).Delete(&model.Stat{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete stat %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("stat %d", req.GetId())
	}
	return &emptypb.Empty{}, nil
}

func (r *statRepository) CreateStatKit(ctx context.Context, req *stat.CreateStatKitRequest) (*stat.StatKit, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}

	statIDs := dedupInt32(req.GetStatIds())

	var created *model.StatKit
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m := &model.StatKit{Name: req.GetName()}
		if err := tx.Create(m).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return AlreadyExistsf("stat kit %q", req.GetName())
			}
			return Wrap(err, "create stat kit")
		}

		if len(statIDs) > 0 {
			var stats []model.Stat
			if err := tx.Find(&stats, statIDs).Error; err != nil {
				return Wrap(err, "load stats")
			}
			if len(stats) != len(statIDs) {
				return ErrTagsNotFound
			}
			if err := tx.Model(&model.StatKit{IdType: model.IdType{Id: m.Id}}).
				Association("Stats").Replace(stats); err != nil {
				return Wrap(err, "replace stats")
			}
		}
		created = m
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetStatKit(ctx, &stat.GetStatKitRequest{Id: int32(created.Id)})
}

func (r *statRepository) GetStatKit(ctx context.Context, req *stat.GetStatKitRequest) (*stat.StatKit, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	var m model.StatKit
	if err := r.db.WithContext(ctx).
		Preload("Stats").
		First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("stat kit %d", req.GetId())
		}
		return nil, Wrap(err, "get stat kit %d", req.GetId())
	}
	return statKitToProto(&m), nil
}

func (r *statRepository) GetStatKits(ctx context.Context, req *stat.GetStatKitsRequest) (*stat.GetStatKitsResponse, error) {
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
	take := clampTake(req.GetTake())

	base := func(q *gorm.DB) *gorm.DB {
		if req.Search != nil && req.GetSearch() != "" {
			like := "%" + req.GetSearch() + "%"
			q = q.Where("name ILIKE ?", like)
		}
		return q
	}

	var total int64
	if err := base(r.db.WithContext(ctx).Model(&model.StatKit{})).Count(&total).Error; err != nil {
		return nil, Wrap(err, "count stat kits")
	}

	var rows []model.StatKit
	if err := base(r.db.WithContext(ctx).Model(&model.StatKit{})).
		Preload("Stats").
		Order("id DESC").
		Offset(skip).
		Limit(take).
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list stat kits")
	}

	out := make([]*stat.StatKit, 0, len(rows))
	for i := range rows {
		out = append(out, statKitToProto(&rows[i]))
	}
	return &stat.GetStatKitsResponse{Data: out, Total: int32(total)}, nil
}

func (r *statRepository) UpdateStatKit(ctx context.Context, req *stat.UpdateStatKitRequest) (*stat.StatKit, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	statIDs := dedupInt32(req.GetStatIds())

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{}
		if req.Name != nil {
			updates["name"] = req.GetName()
		}
		if len(updates) > 0 {
			if err := tx.Model(&model.StatKit{}).
				Where("id = ?", req.GetId()).
				Updates(updates).Error; err != nil {
				return Wrap(err, "update stat kit %d", req.GetId())
			}
		}

		if len(statIDs) > 0 {
			var stats []model.Stat
			if err := tx.Find(&stats, statIDs).Error; err != nil {
				return Wrap(err, "load stats")
			}
			if len(stats) != len(statIDs) {
				return ErrTagsNotFound
			}
			if err := tx.Model(&model.StatKit{IdType: model.IdType{Id: int(req.GetId())}}).
				Association("Stats").Replace(stats); err != nil {
				return Wrap(err, "replace stats")
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetStatKit(ctx, &stat.GetStatKitRequest{Id: req.GetId()})
}

func (r *statRepository) DeleteStatKit(ctx context.Context, req *stat.DeleteStatKitRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	res := r.db.WithContext(ctx).Delete(&model.StatKit{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete stat kit %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("stat kit %d", req.GetId())
	}
	return &emptypb.Empty{}, nil
}

func statToProto(m *model.Stat) *stat.Stat {
	if m == nil {
		return nil
	}
	return &stat.Stat{
		Id:          int32(m.Id),
		Name:        m.Name,
		Description: m.Description,
		Formula:     m.Formula,
	}
}
