package repository

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type RoleRepository interface {
	FindByName(roleName string) (uuid.UUID, error)
	FindAllRoles() []uuid.UUID
	FindAllRolesFromUser(userId uuid.UUID) []uuid.UUID
	FindAllRolesFromGroups(userId uuid.UUID, organizationID uuid.UUID) []uuid.UUID
	FindAllRolesWithDetails() ([]domain.Roles, error)
	FindRolesByIDs(ids []uuid.UUID) ([]domain.Roles, error)
	FindNamesByIDs(ids []uuid.UUID) []string
	AssignRoles(userID uuid.UUID, roleIDs []uuid.UUID) error
	DeleteUserRoles(userID uuid.UUID) error
}

type roleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) RoleRepository {
	return &roleRepository{db: db}
}

func (r *roleRepository) FindAllRoles() []uuid.UUID {
	var roles []uuid.UUID

	r.db.Model(&domain.Roles{}).
		Where("active = ?", true).
		Pluck("id", &roles)

	return roles
}

func (r *roleRepository) FindAllRolesFromUser(userId uuid.UUID) []uuid.UUID {
	var roles []uuid.UUID

	r.db.Model(&domain.UserRole{}).
		Where("user_id = ?", userId).
		Pluck("role_id", &roles)

	return roles
}

func (r *roleRepository) FindAllRolesFromGroups(userId uuid.UUID, organizationID uuid.UUID) []uuid.UUID {
	var roles []uuid.UUID

	r.db.Model(&domain.RoleGroupRole{}).
		Joins("JOIN user_role_groups urg ON urg.group_id = role_group_roles.group_id").
		Where("urg.user_id = ?", userId).
		Pluck("role_group_roles.role_id", &roles)

	return roles
}

func (r *roleRepository) FindAllRolesWithDetails() ([]domain.Roles, error) {
	var roles []domain.Roles

	if err := r.db.Order("name ASC").Find(&roles).Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar roles", err)
	}

	return roles, nil
}

func (r *roleRepository) FindRolesByIDs(ids []uuid.UUID) ([]domain.Roles, error) {
	var roles []domain.Roles

	if len(ids) == 0 {
		return roles, nil
	}

	if err := r.db.Where("id IN ?", ids).Order("name ASC").Find(&roles).Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar roles", err)
	}

	return roles, nil
}

func (r *roleRepository) DeleteUserRoles(userID uuid.UUID) error {
	if err := r.db.Where("user_id = ?", userID).Delete(&domain.UserRole{}).Error; err != nil {
		return apperror.InternalServerError("Erro ao remover roles do usuário", err)
	}

	return nil
}

func (r *roleRepository) AssignRoles(userID uuid.UUID, roleIDs []uuid.UUID) error {
	if len(roleIDs) == 0 {
		return nil
	}

	userRoles := make([]domain.UserRole, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		userRoles = append(userRoles, domain.UserRole{
			UserID: userID,
			RoleID: roleID,
		})
	}

	if err := r.db.Create(&userRoles).Error; err != nil {
		return apperror.InternalServerError("Erro ao atribuir roles ao usuário", err)
	}

	return nil
}

func (r *roleRepository) FindNamesByIDs(ids []uuid.UUID) []string {
	var names []string

	if len(ids) == 0 {
		return names
	}

	r.db.Model(&domain.Roles{}).
		Where("id IN ?", ids).
		Pluck("name", &names)

	return names
}

func (r *roleRepository) FindByName(roleName string) (uuid.UUID, error) {
	var role domain.Roles

	result := r.db.Where("name = ?", roleName).First(&role)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return uuid.Nil, apperror.Unauthorized("Credenciais inválidas", nil)
		}

		return uuid.Nil, apperror.InternalServerError("Erro ao localizar usuário no banco de dados", result.Error)
	}

	return role.ID, nil
}
