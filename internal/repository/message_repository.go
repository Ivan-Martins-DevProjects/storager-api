package repository

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type MessageRepository interface {
	Create(message domain.Message) error
	MarkCompleted(id uuid.UUID, sentAt time.Time) error
	MarkError(id uuid.UUID, errorMessage string) error
}

type messageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) Create(message domain.Message) error {
	if err := r.db.Create(&message).Error; err != nil {
		return apperror.InternalServerError("Erro ao registrar mensagem de e-mail", err)
	}

	return nil
}

func (r *messageRepository) MarkCompleted(id uuid.UUID, sentAt time.Time) error {
	if err := r.db.
		Model(&domain.Message{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        domain.MessageStatusCompleted,
			"error_message": "",
			"sent_at":       sentAt,
		}).Error; err != nil {
		return apperror.InternalServerError("Erro ao atualizar mensagem de e-mail", err)
	}

	return nil
}

func (r *messageRepository) MarkError(id uuid.UUID, errorMessage string) error {
	if err := r.db.
		Model(&domain.Message{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        domain.MessageStatusError,
			"error_message": errorMessage,
		}).Error; err != nil {
		return apperror.InternalServerError("Erro ao registrar falha da mensagem de e-mail", err)
	}

	return nil
}
