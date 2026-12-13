package repository

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type EmailVerificationRepository interface {
	Create(token domain.EmailVerificationToken) error
	FindValidByHash(hash string) (*domain.EmailVerificationToken, error)
	MarkUsed(id uuid.UUID) error
	DeleteByUserID(userID uuid.UUID) error
}

type emailVerificationRepository struct {
	db *gorm.DB
}

func NewEmailVerificationRepository(db *gorm.DB) EmailVerificationRepository {
	return &emailVerificationRepository{db: db}
}

func (r *emailVerificationRepository) Create(token domain.EmailVerificationToken) error {
	if err := r.db.Create(&token).Error; err != nil {
		return apperror.InternalServerError("Erro ao criar token de verificação de e-mail", err)
	}

	return nil
}

func (r *emailVerificationRepository) FindValidByHash(hash string) (*domain.EmailVerificationToken, error) {
	var token domain.EmailVerificationToken

	result := r.db.
		Where("token_hash = ? AND used_at IS NULL AND expires_at > ?", hash, time.Now()).
		First(&token)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.BadRequest("Token de verificação inválido ou expirado", nil)
		}

		return nil, apperror.InternalServerError("Erro ao validar token de verificação de e-mail", result.Error)
	}

	return &token, nil
}

func (r *emailVerificationRepository) MarkUsed(id uuid.UUID) error {
	result := r.db.
		Model(&domain.EmailVerificationToken{}).
		Where("id = ? AND used_at IS NULL", id).
		Update("used_at", time.Now())
	if result.Error != nil {
		return apperror.InternalServerError("Erro ao invalidar token de verificação de e-mail", result.Error)
	}

	if result.RowsAffected == 0 {
		return apperror.BadRequest("Token de verificação inválido ou expirado", nil)
	}

	return nil
}

func (r *emailVerificationRepository) DeleteByUserID(userID uuid.UUID) error {
	if err := r.db.
		Where("user_id = ?", userID).
		Delete(&domain.EmailVerificationToken{}).
		Error; err != nil {
		return apperror.InternalServerError("Erro ao invalidar tokens de verificação anteriores", err)
	}

	return nil
}
