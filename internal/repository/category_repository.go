package repository

import (
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type CategoryRepository interface {
	List(pg *Pagination, search string, organizationID uuid.UUID) ([]domain.Category, *Pagination, error)
	ListAll(organizationID uuid.UUID) ([]domain.Category, error)
	FindByID(id uuid.UUID, organizationID uuid.UUID) (*domain.Category, error)
	Create(category domain.Category) error
	Update(category domain.Category) error
	Delete(id uuid.UUID, organizationID uuid.UUID) error
	Count(search string, organizationID uuid.UUID) (int64, error)
	CountStockItems(categoryID uuid.UUID, organizationID uuid.UUID) (int64, error)
}

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) List(pg *Pagination, search string, organizationID uuid.UUID) ([]domain.Category, *Pagination, error) {
	var categories []domain.Category

	query := r.db.Model(&domain.Category{}).Where("organization_id = ?", organizationID)
	query = applyCategorySearch(query, search)

	if err := query.
		Order("name ASC").
		Limit(pg.PageSize).
		Offset(pg.Offset).
		Find(&categories).
		Error; err != nil {
		return nil, pg, err
	}

	return categories, pg, nil
}

func (r *categoryRepository) ListAll(organizationID uuid.UUID) ([]domain.Category, error) {
	var categories []domain.Category

	if err := r.db.Where("organization_id = ?", organizationID).Order("name ASC").Find(&categories).Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar categorias", err)
	}

	return categories, nil
}

func (r *categoryRepository) FindByID(id uuid.UUID, organizationID uuid.UUID) (*domain.Category, error) {
	var category domain.Category

	result := r.db.First(&category, "id = ? AND organization_id = ?", id, organizationID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Categoria não encontrada", result.Error)
		}

		return nil, apperror.InternalServerError("Erro ao buscar categoria", result.Error)
	}

	return &category, nil
}

func (r *categoryRepository) Create(category domain.Category) error {
	if err := r.db.Create(&category).Error; err != nil {
		if isUniqueViolation(err) {
			return apperror.BadRequest("Já existe uma categoria com esse nome", err)
		}

		return apperror.InternalServerError("Erro ao criar categoria", err)
	}

	return nil
}

func (r *categoryRepository) Update(category domain.Category) error {
	if err := r.db.Save(&category).Error; err != nil {
		if isUniqueViolation(err) {
			return apperror.BadRequest("Já existe uma categoria com esse nome", err)
		}

		return apperror.InternalServerError("Erro ao atualizar categoria", err)
	}

	return nil
}

func (r *categoryRepository) Delete(id uuid.UUID, organizationID uuid.UUID) error {
	result := r.db.Delete(&domain.Category{}, "id = ? AND organization_id = ?", id, organizationID)
	if result.Error != nil {
		return apperror.InternalServerError("Erro ao excluir categoria", result.Error)
	}

	if result.RowsAffected == 0 {
		return apperror.NotFound("Categoria não encontrada", nil)
	}

	return nil
}

func (r *categoryRepository) Count(search string, organizationID uuid.UUID) (int64, error) {
	var total int64

	query := r.db.Model(&domain.Category{}).Where("organization_id = ?", organizationID)
	query = applyCategorySearch(query, search)

	if err := query.Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar categorias", err)
	}

	return total, nil
}

func (r *categoryRepository) CountStockItems(categoryID uuid.UUID, organizationID uuid.UUID) (int64, error) {
	var total int64

	if err := r.db.
		Model(&domain.StockItem{}).
		Where("category_id = ? AND organization_id = ?", categoryID, organizationID).
		Count(&total).
		Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar itens da categoria", err)
	}

	return total, nil
}

func applyCategorySearch(query *gorm.DB, search string) *gorm.DB {
	search = strings.TrimSpace(search)
	if search == "" {
		return query
	}

	return query.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(search)+"%")
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}

	message := strings.ToLower(err.Error())

	return strings.Contains(message, "unique constraint") || strings.Contains(message, "duplicate")
}
