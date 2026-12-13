package repository

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type StockRepository interface {
	ListAllStockItems(pg *Pagination, categoryID *uuid.UUID, organizationID uuid.UUID) ([]domain.StockItem, *Pagination, error)
	CreateStockItem(input domain.StockItem) error
	UpdateStockItem(input domain.StockItem) error
	FindStockItemByID(id uuid.UUID, organizationID uuid.UUID) (*domain.StockItem, error)
	FindStockItemByName(name string, organizationID uuid.UUID) (*domain.StockItem, error)
	CountAllStockItems(categoryID *uuid.UUID, organizationID uuid.UUID) (int64, error)
}

type stockRepository struct {
	db *gorm.DB
}

func NewStockRepository(db *gorm.DB) StockRepository {
	return &stockRepository{db: db}
}

func (s *stockRepository) ListAllStockItems(pg *Pagination, categoryID *uuid.UUID, organizationID uuid.UUID) ([]domain.StockItem, *Pagination, error) {
	var items []domain.StockItem

	query := s.db.Model(&domain.StockItem{}).Where("active = ? AND organization_id = ?", true, organizationID)
	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}

	if err := query.
		Preload("Category").
		Order("id ASC").
		Limit(pg.PageSize).
		Offset(pg.Offset).
		Find(&items).
		Error; err != nil {
		return nil, pg, err
	}

	return items, pg, nil
}

func (s *stockRepository) CreateStockItem(input domain.StockItem) error {
	return s.db.Create(&input).Error
}

func (s *stockRepository) UpdateStockItem(input domain.StockItem) error {
	return s.db.
		Model(&domain.StockItem{}).
		Where("id = ? AND organization_id = ?", input.ID, input.OrganizationID).
		Updates(map[string]any{
			"name":        input.Name,
			"description": input.Description,
			"category_id": input.CategoryID,
			"active":      input.Active,
		}).
		Error
}

func (s *stockRepository) FindStockItemByID(id uuid.UUID, organizationID uuid.UUID) (*domain.StockItem, error) {
	var item domain.StockItem

	result := s.db.Preload("Category").First(&item, "id = ? AND organization_id = ?", id, organizationID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Item de estoque não encontrado", result.Error)
		}

		return nil, apperror.InternalServerError("Erro ao buscar item de estoque", result.Error)
	}

	return &item, nil
}

func (s *stockRepository) FindStockItemByName(name string, organizationID uuid.UUID) (*domain.StockItem, error) {
	var item domain.StockItem

	result := s.db.
		Preload("Category").
		Where("LOWER(name) = LOWER(?) AND organization_id = ?", name, organizationID).
		First(&item)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, apperror.InternalServerError("Erro ao buscar item de estoque", result.Error)
	}

	return &item, nil
}

func (s *stockRepository) CountAllStockItems(categoryID *uuid.UUID, organizationID uuid.UUID) (int64, error) {
	var total int64

	query := s.db.Model(&domain.StockItem{}).Where("active = ? AND organization_id = ?", true, organizationID)
	if categoryID != nil {
		query = query.Where("category_id = ?", *categoryID)
	}

	if err := query.Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar todos os itens do estoque", err)
	}

	return total, nil
}
