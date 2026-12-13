package repository

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type OrganizationRepository interface {
	Create(organization domain.Organization) error
	FindByID(id uuid.UUID) (*domain.Organization, error)
	FindByEmail(email string) (*domain.Organization, error)
	Update(organization domain.Organization) error
	Delete(id uuid.UUID) error
	ListAll() ([]domain.Organization, error)
	Count() (int64, error)
}

type organizationRepository struct {
	db *gorm.DB
}

func NewOrganizationRepository(db *gorm.DB) OrganizationRepository {
	return &organizationRepository{db: db}
}

func (r *organizationRepository) Create(organization domain.Organization) error {
	if err := r.db.Create(&organization).Error; err != nil {
		if isUniqueViolation(err) {
			return apperror.BadRequest("Já existe uma organização com esse email", err)
		}

		return apperror.InternalServerError("Erro ao criar organização", err)
	}

	return nil
}

func (r *organizationRepository) FindByID(id uuid.UUID) (*domain.Organization, error) {
	var organization domain.Organization

	result := r.db.First(&organization, "id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Organização não encontrada", result.Error)
		}

		return nil, apperror.InternalServerError("Erro ao buscar organização", result.Error)
	}

	return &organization, nil
}

func (r *organizationRepository) FindByEmail(email string) (*domain.Organization, error) {
	var organization domain.Organization

	result := r.db.Where("email = ?", email).First(&organization)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Organização não encontrada", result.Error)
		}

		return nil, apperror.InternalServerError("Erro ao buscar organização", result.Error)
	}

	return &organization, nil
}

func (r *organizationRepository) Update(organization domain.Organization) error {
	if err := r.db.
		Model(&domain.Organization{}).
		Where("id = ?", organization.ID).
		Updates(map[string]any{
			"name":     organization.Name,
			"email":    organization.Email,
			"document": organization.Document,
			"phone":    organization.Phone,
			"address":  organization.Address,
		}).Error; err != nil {
		if isUniqueViolation(err) {
			return apperror.BadRequest("Já existe uma organização com esse email", err)
		}

		return apperror.InternalServerError("Erro ao atualizar organização", err)
	}

	return nil
}

func (r *organizationRepository) Delete(id uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		tenantTables := []any{
			&domain.StockMovement{},
			&domain.FinalizedCountingItem{},
			&domain.IndividualEntry{},
			&domain.CountingItem{},
			&domain.CountingProcess{},
			&domain.StockProduct{},
			&domain.StockItem{},
			&domain.Category{},
		}

		for _, model := range tenantTables {
			if err := tx.Where("organization_id = ?", id).Delete(model).Error; err != nil {
				return apperror.InternalServerError("Erro ao excluir dados da organização", err)
			}
		}

		if err := tx.Exec(
			"DELETE FROM role_group_roles WHERE group_id IN (SELECT id FROM role_groups WHERE organization_id = ?)",
			id.String(),
		).Error; err != nil {
			return apperror.InternalServerError("Erro ao excluir permissões dos grupos", err)
		}

		if err := tx.Exec(
			"DELETE FROM user_role_groups WHERE user_id IN (SELECT id FROM users WHERE organization_id = ?) OR group_id IN (SELECT id FROM role_groups WHERE organization_id = ?)",
			id.String(),
			id.String(),
		).Error; err != nil {
			return apperror.InternalServerError("Erro ao excluir grupos dos usuários", err)
		}

		if err := tx.Exec(
			"DELETE FROM user_roles WHERE user_id IN (SELECT id FROM users WHERE organization_id = ?)",
			id.String(),
		).Error; err != nil {
			return apperror.InternalServerError("Erro ao excluir roles dos usuários", err)
		}

		if err := tx.Where("organization_id = ?", id).Delete(&domain.RoleGroup{}).Error; err != nil {
			return apperror.InternalServerError("Erro ao excluir grupos de permissões", err)
		}

		if err := tx.Unscoped().Where("organization_id = ?", id).Delete(&domain.User{}).Error; err != nil {
			return apperror.InternalServerError("Erro ao excluir usuários da organização", err)
		}

		result := tx.Delete(&domain.Organization{}, "id = ?", id)
		if result.Error != nil {
			return apperror.InternalServerError("Erro ao excluir organização", result.Error)
		}

		if result.RowsAffected == 0 {
			return apperror.NotFound("Organização não encontrada", nil)
		}

		return nil
	})
}

func (r *organizationRepository) ListAll() ([]domain.Organization, error) {
	var organizations []domain.Organization

	if err := r.db.Order("name ASC").Find(&organizations).Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar organizações", err)
	}

	return organizations, nil
}

func (r *organizationRepository) Count() (int64, error) {
	var total int64

	if err := r.db.Model(&domain.Organization{}).Count(&total).Error; err != nil {
		return 0, apperror.InternalServerError("Erro ao contabilizar organizações", err)
	}

	return total, nil
}
