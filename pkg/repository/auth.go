package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"dfserver/pkg/model"
)

type AuthRepository interface {
	UpdatePasswordHash(ctx context.Context, id int, newHash string) error
}

type authRepository struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) (AuthRepository, error) {
	if db == nil {
		return nil, errors.New("repository: nil db")
	}
	return &authRepository{db: db}, nil
}

var _ AuthRepository = (*authRepository)(nil)

// UpdatePasswordHash обновляет хеш пароля пользователя.
// Идемпотентна: если хеш уже равен newHash, вернёт nil (без ошибки NotFound).
func (r *authRepository) UpdatePasswordHash(ctx context.Context, id int, newHash string) error {
	if id <= 0 {
		return Requiredf("id")
	}
	if newHash == "" {
		return Requiredf("new_hash")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	// Проверяем существование отдельно только если нужно отличить
	// «not found» от «нечего менять». Здесь — идемпотентность важнее.
	// Если бизнес-логике критично знать, что пользователя нет —
	// раскомментируй блок ниже.
	//
	// var exists bool
	// if err := r.db.WithContext(ctx).
	//     Model(&model.User{}).
	//     Select("1").
	//     Where("id = ?", id).
	//     Limit(1).
	//     Scan(&exists).Error; err != nil {
	//     return Wrap(err, "check user %d exists", id)
	// }
	// if !exists {
	//     return NotFoundf("user %d", id)
	// }

	updates := map[string]any{
		"password_hash": newHash,
	}
	// Обновляем updated_at только если такая колонка есть в модели.
	// GORM сам не обновит её при Update(column, value).
	if hasUpdatedAt(r.db) {
		updates["updated_at"] = time.Now()
	}

	res := r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", id).
		Updates(updates)
	if res.Error != nil {
		return Wrap(res.Error, "update password hash for user %d", id)
	}
	// RowsAffected == 0 здесь НЕ означает not found:
	// БД не обновляет строку, если значение не изменилось.
	// Если бизнес-логике нужно 100% отличить — используй блок выше.
	return nil
}

// hasUpdatedAt проверяет, есть ли в модели User поле UpdatedAt.
// Кешировать результат, если вызывается часто.
func hasUpdatedAt(db *gorm.DB) bool {
	if db == nil || db.Statement == nil || db.Statement.Schema == nil {
		return false
	}
	_, ok := db.Statement.Schema.FieldsByDBName["updated_at"]
	return ok
}
