package repository

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type PasswordResetRepository interface {
	Create(token domain.PasswordResetToken) error
	FindValidByHash(hash string) (*domain.PasswordResetToken, error)
	MarkUsed(id uuid.UUID) error
	DeleteByUserID(userID uuid.UUID) error
}

type passwordResetRepository struct {
	db *gorm.DB
}

func NewPasswordResetRepository(db *gorm.DB) PasswordResetRepository {
	return &passwordResetRepository{db: db}
}

func (r *passwordResetRepository) Create(token domain.PasswordResetToken) error {
	if err := r.db.Create(&token).Error; err != nil {
		return apperror.InternalServerError("Erro ao criar token de recuperação de senha", err)
	}

	return nil
}

func (r *passwordResetRepository) FindValidByHash(hash string) (*domain.PasswordResetToken, error) {
	var token domain.PasswordResetToken

	result := r.db.
		Where("token_hash = ? AND used_at IS NULL AND expires_at > ?", hash, time.Now()).
		First(&token)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.BadRequest("Token inválido ou expirado", nil)
		}

		return nil, apperror.InternalServerError("Erro ao validar token de recuperação de senha", result.Error)
	}

	return &token, nil
}

func (r *passwordResetRepository) MarkUsed(id uuid.UUID) error {
	result := r.db.
		Model(&domain.PasswordResetToken{}).
		Where("id = ? AND used_at IS NULL", id).
		Update("used_at", time.Now())
	if result.Error != nil {
		return apperror.InternalServerError("Erro ao invalidar token de recuperação de senha", result.Error)
	}

	if result.RowsAffected == 0 {
		return apperror.BadRequest("Token inválido ou expirado", nil)
	}

	return nil
}

func (r *passwordResetRepository) DeleteByUserID(userID uuid.UUID) error {
	if err := r.db.
		Where("user_id = ?", userID).
		Delete(&domain.PasswordResetToken{}).
		Error; err != nil {
		return apperror.InternalServerError("Erro ao invalidar tokens de recuperação de senha anteriores", err)
	}

	return nil
}
