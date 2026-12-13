package repository

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type DashboardRepository interface {
	CountActiveStockItems(organizationID uuid.UUID) (int64, error)
	SumStockQuantity(organizationID uuid.UUID) (int64, error)
	CountOutOfStockItems(organizationID uuid.UUID) (int64, error)
	CountCategories(organizationID uuid.UUID) (int64, error)
	CountProcesses(status domain.CountingStatus, organizationID uuid.UUID) (int64, error)
	ListRecentMovements(limit int, organizationID uuid.UUID) ([]domain.StockMovement, error)
	ListMovementsSince(since time.Time, organizationID uuid.UUID) ([]domain.StockMovement, error)
}

type dashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) DashboardRepository {
	return &dashboardRepository{db: db}
}

func (r *dashboardRepository) CountActiveStockItems(organizationID uuid.UUID) (int64, error) {
	var total int64

	if err := r.db.
		Model(&domain.StockItem{}).
		Where("active = ? AND organization_id = ?", true, organizationID).
		Count(&total).
		Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar itens do estoque", err)
	}

	return total, nil
}

func (r *dashboardRepository) SumStockQuantity(organizationID uuid.UUID) (int64, error) {
	var total int64

	if err := r.db.
		Model(&domain.StockItem{}).
		Where("active = ? AND organization_id = ?", true, organizationID).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&total).
		Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao somar unidades do estoque", err)
	}

	return total, nil
}

func (r *dashboardRepository) CountOutOfStockItems(organizationID uuid.UUID) (int64, error) {
	var total int64

	if err := r.db.
		Model(&domain.StockItem{}).
		Where("active = ? AND quantity <= 0 AND organization_id = ?", true, organizationID).
		Count(&total).
		Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar itens sem estoque", err)
	}

	return total, nil
}

func (r *dashboardRepository) CountCategories(organizationID uuid.UUID) (int64, error) {
	var total int64

	if err := r.db.Model(&domain.Category{}).
		Where("organization_id = ?", organizationID).
		Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar categorias", err)
	}

	return total, nil
}

func (r *dashboardRepository) CountProcesses(status domain.CountingStatus, organizationID uuid.UUID) (int64, error) {
	var total int64

	if err := r.db.
		Model(&domain.CountingProcess{}).
		Where("status = ? AND organization_id = ?", status, organizationID).
		Count(&total).
		Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar processos de contagem", err)
	}

	return total, nil
}

func (r *dashboardRepository) ListRecentMovements(limit int, organizationID uuid.UUID) ([]domain.StockMovement, error) {
	var movements []domain.StockMovement

	if err := r.db.
		Where("organization_id = ?", organizationID).
		Order("created_at DESC, date DESC").
		Limit(limit).
		Find(&movements).
		Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar movimentações recentes", err)
	}

	return movements, nil
}

func (r *dashboardRepository) ListMovementsSince(since time.Time, organizationID uuid.UUID) ([]domain.StockMovement, error) {
	var movements []domain.StockMovement

	if err := r.db.
		Where("date >= ? AND organization_id = ?", since, organizationID).
		Order("date ASC").
		Find(&movements).
		Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar movimentações do período", err)
	}

	return movements, nil
}
