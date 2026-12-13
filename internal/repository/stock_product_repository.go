package repository

import (
	"gorm.io/gorm"

	"github.com/google/uuid"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	queryfilter "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/query_filter"
)

type StockProductRepository interface {
	ListAllStockProducts(pg *Pagination, id uuid.UUID, filters []queryfilter.Filter, organizationID uuid.UUID) ([]domain.StockProduct, error)
	CountAllStockProducts(id uuid.UUID, organizationID uuid.UUID) (int64, error)
}

type stockProductRepository struct {
	db *gorm.DB
}

func NewStockProductRepository(db *gorm.DB) StockProductRepository {
	return &stockProductRepository{db: db}
}

func (s *stockProductRepository) ListAllStockProducts(pg *Pagination, id uuid.UUID, filters []queryfilter.Filter, organizationID uuid.UUID) ([]domain.StockProduct, error) {
	var items []domain.StockProduct

	query := s.db.Model(&domain.StockProduct{}).
		Where("stock_item_id = ? AND organization_id = ?", id, organizationID)

	query, err := queryfilter.Apply(
		query,
		filters,
		queryfilter.StockProductFields,
	)
	if err != nil {
		return nil, err
	}

	if err := query.
		Order("id ASC").
		Limit(pg.PageSize).
		Offset(pg.Offset).
		Find(&items).Error; err != nil {
		return nil, err
	}

	return items, nil
}

func (s *stockProductRepository) CountAllStockProducts(id uuid.UUID, organizationID uuid.UUID) (int64, error) {
	var count int64

	err := s.db.
		Model(&domain.StockProduct{}).
		Where("stock_item_id = ? AND organization_id = ?", id, organizationID).
		Count(&count).Error

	return count, err
}
