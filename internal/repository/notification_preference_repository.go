package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type NotificationPreferenceRepository interface {
	ListByOrganization(organizationID uuid.UUID) ([]domain.NotificationPreference, error)
	ListUserIDsByType(organizationID uuid.UUID, notificationType domain.NotificationType) ([]uuid.UUID, error)
	ReplaceForOrganization(organizationID uuid.UUID, preferences []domain.NotificationPreference) error
}

type notificationPreferenceRepository struct {
	db *gorm.DB
}

func NewNotificationPreferenceRepository(db *gorm.DB) NotificationPreferenceRepository {
	return &notificationPreferenceRepository{db: db}
}

func (r *notificationPreferenceRepository) ListByOrganization(organizationID uuid.UUID) ([]domain.NotificationPreference, error) {
	var preferences []domain.NotificationPreference

	if err := r.db.
		Where("organization_id = ?", organizationID).
		Order("type ASC, created_at ASC").
		Find(&preferences).Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar preferências de notificação", err)
	}

	return preferences, nil
}

func (r *notificationPreferenceRepository) ListUserIDsByType(organizationID uuid.UUID, notificationType domain.NotificationType) ([]uuid.UUID, error) {
	var userIDs []uuid.UUID

	if err := r.db.
		Model(&domain.NotificationPreference{}).
		Where("organization_id = ? AND type = ?", organizationID, notificationType).
		Distinct("user_id").
		Pluck("user_id", &userIDs).Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao buscar destinatários de notificação", err)
	}

	return userIDs, nil
}

func (r *notificationPreferenceRepository) ReplaceForOrganization(organizationID uuid.UUID, preferences []domain.NotificationPreference) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Where("organization_id = ?", organizationID).
			Delete(&domain.NotificationPreference{}).Error; err != nil {
			return apperror.InternalServerError("Erro ao limpar preferências de notificação", err)
		}

		if len(preferences) == 0 {
			return nil
		}

		if err := tx.Create(&preferences).Error; err != nil {
			return apperror.InternalServerError("Erro ao salvar preferências de notificação", err)
		}

		return nil
	})
}
