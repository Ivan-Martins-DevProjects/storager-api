package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type TutorialRepository interface {
	EnsureForUser(userID uuid.UUID) error
	FindByUserID(userID uuid.UUID) ([]domain.Tutorial, error)
	UpdateStatus(userID uuid.UUID, tutorialID string, status string) error
	ResetForUser(userID uuid.UUID) error
}

type tutorialRepository struct {
	db *gorm.DB
}

func NewTutorialRepository(db *gorm.DB) TutorialRepository {
	return &tutorialRepository{db: db}
}

// EnsureForUser cria, sem sobrescrever o progresso existente, as linhas dos
// tutoriais atuais para o usuário.
func (r *tutorialRepository) EnsureForUser(userID uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, definition := range domain.TutorialCatalog {
			tutorial := domain.Tutorial{
				ID:          definition.ID,
				UserID:      userID,
				Description: definition.Description,
				Status:      domain.TutorialStatusPending,
			}

			if err := tx.
				Clauses(clause.OnConflict{DoNothing: true}).
				Create(&tutorial).Error; err != nil {
				return apperror.InternalServerError("Erro ao preparar tutoriais do usuário", err)
			}
		}

		return nil
	})
}

func (r *tutorialRepository) FindByUserID(userID uuid.UUID) ([]domain.Tutorial, error) {
	var tutorials []domain.Tutorial

	if err := r.db.
		Where("user_id = ?", userID).
		Order("created_at ASC, id ASC").
		Find(&tutorials).Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar tutoriais do usuário", err)
	}

	return tutorials, nil
}

func (r *tutorialRepository) UpdateStatus(userID uuid.UUID, tutorialID string, status string) error {
	result := r.db.
		Model(&domain.Tutorial{}).
		Where("user_id = ? AND id = ?", userID, tutorialID).
		Update("status", status)

	if result.Error != nil {
		return apperror.InternalServerError("Erro ao atualizar o tutorial", result.Error)
	}

	if result.RowsAffected == 0 {
		return apperror.NotFound("Tutorial não encontrado para o usuário", nil)
	}

	return nil
}

func (r *tutorialRepository) ResetForUser(userID uuid.UUID) error {
	result := r.db.
		Model(&domain.Tutorial{}).
		Where("user_id = ?", userID).
		Update("status", domain.TutorialStatusPending)

	if result.Error != nil {
		return apperror.InternalServerError("Erro ao redefinir tutoriais do usuário", result.Error)
	}

	return nil
}
