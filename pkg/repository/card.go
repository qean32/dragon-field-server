package repository

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"

	"dfserver/gen/api/card"
	file "dfserver/gen/api/file"
	authpkg "dfserver/pkg/auth"
	"dfserver/pkg/model"
)

type FileStorage interface {
	Save(ctx context.Context, file *file.FileUpload) (string, error)
	Delete(ctx context.Context, url string) error
}

type CardRepository interface {
	Create(context.Context, *card.CreateRequest) (*card.Card, error)
	Get(context.Context, *card.GetRequest) (*card.Card, error)
	GetList(context.Context, *card.GetListRequest) (*card.GetListResponse, error)
	Update(context.Context, *card.UpdateRequest) (*card.Card, error)
	Delete(context.Context, *card.DeleteRequest) (*emptypb.Empty, error)
}

type cardRepository struct {
	db      *gorm.DB
	storage FileStorage
	log     *slog.Logger
}

type CardRepositoryOption func(*cardRepository)

func WithCardLogger(l *slog.Logger) CardRepositoryOption {
	return func(r *cardRepository) {
		if l != nil {
			r.log = l
		}
	}
}

func NewCardRepository(db *gorm.DB, storage FileStorage, opts ...CardRepositoryOption) CardRepository {
	r := &cardRepository{
		db:      db,
		storage: storage,
		log:     slog.Default(),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

var _ CardRepository = (*cardRepository)(nil)

const (
	defaultTake = 20
	maxTake     = 100

	maxRelatedDepth = 1
)

func (r *cardRepository) Create(ctx context.Context, req *card.CreateRequest) (*card.Card, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	userId, err := authpkg.UserIdFromContext(ctx)
	if err != nil {
		return nil, Unauthorizedf("user id from context")
	}

	if a := req.GetAttributes(); a != "" && !json.Valid([]byte(a)) {
		return nil, Invalidf("attributes: invalid json")
	}

	label, err := r.saveFile(ctx, req.GetLabel())
	if err != nil {
		return nil, Wrap(err, "save label")
	}

	gallery, err := r.saveFiles(ctx, req.GetGallery())
	if err != nil {
		_ = r.deleteFile(ctx, label)
		return nil, Wrap(err, "save gallery")
	}

	m := &model.Card{
		CategoryId:    int(req.GetCategoryId()),
		SubCategoryId: int(req.GetSubCategoryId()),
		AuthorId:      userId,
		Name:          req.GetName(),
		SubTitle:      req.GetSubtitle(),
		Description:   req.GetDescription(),
		Label:         label,
		Gallery:       gallery,
		Attributes:    req.GetAttributes(),
	}

	tagIDs := dedupInt32(req.GetTagIds())
	if len(tagIDs) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.Tags, tagIDs).Error; err != nil {
			r.cleanupFiles(ctx, label, gallery)
			return nil, Wrap(err, "load tags")
		}
		if len(m.Tags) != len(tagIDs) {
			r.cleanupFiles(ctx, label, gallery)
			return nil, ErrTagsNotFound
		}
	}

	relatedIDs := dedupInt32(req.GetRelatedIds())
	if len(relatedIDs) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.Related, relatedIDs).Error; err != nil {
			r.cleanupFiles(ctx, label, gallery)
			return nil, Wrap(err, "load related")
		}
		if len(m.Related) != len(relatedIDs) {
			r.cleanupFiles(ctx, label, gallery)
			return nil, ErrRelatedNotFound
		}
	}

	complitedIDs := dedupInt32(req.GetComplitedAttributePatternIds())
	if len(complitedIDs) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.ComplitedAttributePatterns, complitedIDs).Error; err != nil {
			r.cleanupFiles(ctx, label, gallery)
			return nil, Wrap(err, "load complited attribute patterns")
		}
		if len(m.ComplitedAttributePatterns) != len(complitedIDs) {
			r.cleanupFiles(ctx, label, gallery)
			return nil, ErrComplitedPatternsNotFound
		}
	}

	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		r.cleanupFiles(ctx, label, gallery)
		return nil, Wrap(err, "create card")
	}

	return r.reload(ctx, m.Id)
}

func (r *cardRepository) Get(ctx context.Context, req *card.GetRequest) (*card.Card, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}

	var m model.Card
	err := r.preload(r.db.WithContext(ctx)).
		First(&m, req.GetId()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFoundf("card %d", req.GetId())
	}
	if err != nil {
		return nil, Wrap(err, "get card %d", req.GetId())
	}

	return cardToProto(&m)
}

func (r *cardRepository) GetList(ctx context.Context, req *card.GetListRequest) (*card.GetListResponse, error) {
	if req == nil {
		return nil, ErrReqNil
	}

	skip := int(req.GetSkip())
	if skip < 0 {
		skip = 0
	}
	take := int(req.GetTake())
	if take <= 0 {
		take = defaultTake
	}
	if take > maxTake {
		take = maxTake
	}

	applyFilters := func(q *gorm.DB) *gorm.DB {
		if req.CategoryId != nil {
			q = q.Where("category_id = ?", req.GetCategoryId())
		}
		if req.SubCategoryId != nil {
			q = q.Where("sub_category_id = ?", req.GetSubCategoryId())
		}
		if req.AuthorId != nil {
			q = q.Where("author_id = ?", req.GetAuthorId())
		}
		if req.Search != nil && req.GetSearch() != "" {
			like := "%" + req.GetSearch() + "%"
			q = q.Where("name ILIKE ? OR subtitle ILIKE ?", like, like)
		}
		return q
	}

	tagIDs := dedupInt32(req.GetTagIds())

	countQ := applyFilters(r.db.WithContext(ctx).Model(&model.Card{}))
	if len(tagIDs) > 0 {
		countQ = countQ.
			Joins("JOIN card_tags ct ON ct.card_id = cards.id").
			Where("ct.tag_id IN ?", tagIDs).
			Distinct("cards.id")
	}
	var total int64
	if err := countQ.Count(&total).Error; err != nil {
		return nil, Wrap(err, "count cards")
	}

	listQ := applyFilters(r.db.WithContext(ctx).Model(&model.Card{}))
	if len(tagIDs) > 0 {
		listQ = listQ.
			Joins("JOIN card_tags ct ON ct.card_id = cards.id").
			Where("ct.tag_id IN ?", tagIDs).
			Group("cards.id").
			Having("COUNT(DISTINCT ct.tag_id) = ?", len(tagIDs))
	}

	var rows []model.Card
	if err := r.preload(listQ).
		Order("cards.id DESC").
		Offset(skip).
		Limit(take).
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list cards")
	}

	out := make([]*card.Card, 0, len(rows))
	for i := range rows {
		c, err := cardToProto(&rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}

	return &card.GetListResponse{
		Data:  out,
		Total: int32(total),
	}, nil
}

func (r *cardRepository) Update(ctx context.Context, req *card.UpdateRequest) (_ *card.Card, retErr error) {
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

	var current model.Card
	if err := r.db.WithContext(ctx).
		Select("id", "label", "gallery").
		First(&current, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("card %d", req.GetId())
		}
		return nil, Wrap(err, "load current card %d", req.GetId())
	}

	var (
		uploadedLabel   string
		uploadedGallery []string
	)
	defer func() {
		if retErr != nil {
			r.cleanupFiles(ctx, uploadedLabel, uploadedGallery)
		}
	}()

	updates := map[string]any{}

	if req.CategoryId != nil {
		updates["category_id"] = int(req.GetCategoryId())
	}
	if req.SubCategoryId != nil {
		updates["sub_category_id"] = int(req.GetSubCategoryId())
	}
	if req.Name != nil {
		updates["name"] = req.GetName()
	}
	if req.Subtitle != nil {
		updates["subtitle"] = req.GetSubtitle()
	}
	if req.Description != nil {
		updates["description"] = req.GetDescription()
	}
	if a := req.GetAttributes(); a != "" {
		updates["attributes"] = gorm.Expr("?::jsonb", a)
	}

	finalLabel := current.Label
	if req.Label != nil && len(req.GetLabel().GetContent()) > 0 {
		url, err := r.saveFile(ctx, req.GetLabel())
		if err != nil {
			return nil, Wrap(err, "save label")
		}
		uploadedLabel = url
		finalLabel = url
		updates["label"] = url
	}

	galleryUpdate, finalGallery, err := r.prepareGallery(ctx, req, current.Gallery, &uploadedGallery)
	if err != nil {
		return nil, err
	}
	if galleryUpdate {
		raw, err := json.Marshal(finalGallery)
		if err != nil {
			return nil, Wrap(err, "marshal gallery")
		}
		updates["gallery"] = gorm.Expr("?::jsonb", string(raw))
	}

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.Model(&model.Card{}).
				Where("id = ?", req.GetId()).
				Updates(updates).Error; err != nil {
				return Wrap(err, "update card %d", req.GetId())
			}
		}

		if ids := dedupInt32(req.GetTagIds()); len(ids) > 0 {
			var tags []model.Tag
			if err := tx.Find(&tags, ids).Error; err != nil {
				return Wrap(err, "load tags")
			}
			if len(tags) != len(ids) {
				return ErrTagsNotFound
			}
			if err := tx.Model(&model.Card{IdType: model.IdType{Id: int(req.GetId())}}).
				Association("Tags").Replace(tags); err != nil {
				return Wrap(err, "replace tags")
			}
		}

		if ids := dedupInt32(req.GetRelatedIds()); len(ids) > 0 {
			for _, id := range ids {
				if int(id) == int(req.GetId()) {
					return ErrSelfRelated
				}
			}
			var related []model.Card
			if err := tx.Find(&related, ids).Error; err != nil {
				return Wrap(err, "load related")
			}
			if len(related) != len(ids) {
				return ErrRelatedNotFound
			}
			if err := tx.Model(&model.Card{IdType: model.IdType{Id: int(req.GetId())}}).
				Association("Related").Replace(related); err != nil {
				return Wrap(err, "replace related")
			}
		}

		if ids := dedupInt32(req.GetComplitedAttributePatternIds()); len(ids) > 0 {
			var patterns []model.ComplitedAttributePattern
			if err := tx.Find(&patterns, ids).Error; err != nil {
				return Wrap(err, "load complited attribute patterns")
			}
			if len(patterns) != len(ids) {
				return ErrComplitedPatternsNotFound
			}
			if err := tx.Model(&model.Card{IdType: model.IdType{Id: int(req.GetId())}}).
				Association("ComplitedAttributePatterns").Replace(patterns); err != nil {
				return Wrap(err, "replace complited attribute patterns")
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	live := make(map[string]struct{}, 1+len(finalGallery))
	if finalLabel != "" {
		live[finalLabel] = struct{}{}
	}
	for _, u := range finalGallery {
		live[u] = struct{}{}
	}
	if current.Label != "" {
		if _, ok := live[current.Label]; !ok {
			_ = r.deleteFile(ctx, current.Label)
		}
	}
	if galleryUpdate {
		for _, u := range current.Gallery {
			if _, ok := live[u]; !ok {
				_ = r.deleteFile(ctx, u)
			}
		}
	}

	return r.reload(ctx, int(req.GetId()))
}

func (r *cardRepository) prepareGallery(
	ctx context.Context,
	req *card.UpdateRequest,
	current []string,
	uploaded *[]string,
) (update bool, final []string, err error) {
	hasNewFiles := req.Gallery != nil && len(req.GetGallery()) > 0
	hasExplicitURLs := req.GalleryUrls != nil

	if !hasNewFiles && !hasExplicitURLs {
		return false, current, nil
	}

	var newUrls []string
	if hasNewFiles {
		newUrls, err = r.saveFiles(ctx, req.GetGallery())
		if err != nil {
			return false, nil, Wrap(err, "save gallery")
		}
		*uploaded = newUrls
	}

	var base []string
	if hasExplicitURLs {
		base = req.GetGalleryUrls()
	} else {
		base = current
	}

	final = make([]string, 0, len(base)+len(newUrls))
	final = append(final, base...)
	final = append(final, newUrls...)

	return true, final, nil
}

func (r *cardRepository) Delete(ctx context.Context, req *card.DeleteRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() <= 0 {
		return nil, Requiredf("id")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var current model.Card
	if err := r.db.WithContext(ctx).
		Select("id", "label", "gallery").
		First(&current, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("card %d", req.GetId())
		}
		return nil, Wrap(err, "load card %d", req.GetId())
	}

	res := r.db.WithContext(ctx).Delete(&model.Card{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete card %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("card %d", req.GetId())
	}

	if err := r.deleteFile(ctx, current.Label); err != nil {
		r.log.Warn("card: delete label file", "card_id", current.Id, "url", current.Label, "error", err)
	}
	for _, u := range current.Gallery {
		if err := r.deleteFile(ctx, u); err != nil {
			r.log.Warn("card: delete gallery file", "card_id", current.Id, "url", u, "error", err)
		}
	}

	return &emptypb.Empty{}, nil
}

func (r *cardRepository) preload(q *gorm.DB) *gorm.DB {
	return q.
		Preload("Category").
		Preload("Category.AttributePattern").
		Preload("Category.AttributePattern.Attributes").
		Preload("SubCategory").
		Preload("Author").
		Preload("Tags").
		Preload("Related").
		Preload("ComplitedAttributePatterns").
		Preload("ComplitedAttributePatterns.AttributePattern").
		Preload("ComplitedAttributePatterns.AttributePattern.Attributes")
}

func (r *cardRepository) reload(ctx context.Context, id int) (*card.Card, error) {
	var m model.Card
	if err := r.preload(r.db.WithContext(ctx)).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("card %d", id)
		}
		return nil, Wrap(err, "reload card %d", id)
	}
	return cardToProto(&m)
}

func (r *cardRepository) saveFile(ctx context.Context, f *file.FileUpload) (string, error) {
	if f == nil || len(f.GetContent()) == 0 {
		return "", nil
	}
	if r.storage == nil {
		return "", ErrFileStorageNotConfigured
	}
	return r.storage.Save(ctx, f)
}

func (r *cardRepository) saveFiles(ctx context.Context, files []*file.FileUpload) ([]string, error) {
	if len(files) == 0 {
		return nil, nil
	}
	if r.storage == nil {
		return nil, ErrFileStorageNotConfigured
	}
	out := make([]string, 0, len(files))
	for _, f := range files {
		if f == nil || len(f.GetContent()) == 0 {
			continue
		}
		url, err := r.storage.Save(ctx, f)
		if err != nil {
			for _, u := range out {
				if derr := r.storage.Delete(ctx, u); derr != nil {
					r.log.Warn("card: rollback file", "url", u, "error", derr)
				}
			}
			return nil, err
		}
		out = append(out, url)
	}
	return out, nil
}

func (r *cardRepository) deleteFile(ctx context.Context, url string) error {
	if url == "" || r.storage == nil {
		return nil
	}
	return r.storage.Delete(ctx, url)
}

func (r *cardRepository) cleanupFiles(ctx context.Context, label string, gallery []string) {
	if label != "" {
		if err := r.deleteFile(ctx, label); err != nil {
			r.log.Warn("card: cleanup label", "url", label, "error", err)
		}
	}
	for _, u := range gallery {
		if u == "" {
			continue
		}
		if err := r.deleteFile(ctx, u); err != nil {
			r.log.Warn("card: cleanup gallery", "url", u, "error", err)
		}
	}
}

func dedupInt32(ids []int32) []int32 {
	if len(ids) <= 1 {
		return ids
	}
	seen := make(map[int32]struct{}, len(ids))
	out := make([]int32, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func cardToProto(m *model.Card) (*card.Card, error) {
	return cardToProtoDepth(m, 0)
}

func cardToProtoDepth(m *model.Card, depth int) (*card.Card, error) {
	if m == nil {
		return nil, nil
	}

	out := &card.Card{
		Id:            int32(m.Id),
		CategoryId:    int32(m.CategoryId),
		SubCategoryId: int32(m.SubCategoryId),
		AuthorId:      int32(m.AuthorId),
		Name:          m.Name,
		Subtitle:      m.SubTitle,
		Description:   m.Description,
		Label:         m.Label,
		Gallery:       m.Gallery,
		Attributes:    m.Attributes,
	}
	if !m.CreatedAt.IsZero() {
		out.CreatedAt = timestamppb.New(m.CreatedAt)
	}
	if !m.UpdatedAt.IsZero() {
		out.UpdatedAt = timestamppb.New(m.UpdatedAt)
	}
	if m.Category != nil {
		out.Category = categoryToProto(m.Category)
	}
	if m.SubCategory != nil {
		out.SubCategory = subCategoryToProto(m.SubCategory)
	}
	if m.Author != nil {
		out.Author = userToPublicProto(m.Author)
	}
	for i := range m.Tags {
		out.Tags = append(out.Tags, tagToProto(&m.Tags[i]))
	}

	for i := range m.ComplitedAttributePatterns {
		out.ComplitedAttributePatterns = append(
			out.ComplitedAttributePatterns,
			complitedToProto(&m.ComplitedAttributePatterns[i]),
		)
	}

	if depth < maxRelatedDepth {
		for i := range m.Related {
			rc, err := cardToProtoDepth(&m.Related[i], depth+1)
			if err != nil {
				return nil, err
			}
			out.Related = append(out.Related, rc)
		}
	} else {
		for i := range m.Related {
			out.Related = append(out.Related, &card.Card{Id: int32(m.Related[i].Id)})
		}
	}
	return out, nil
}
