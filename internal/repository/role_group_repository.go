package repository

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type RoleGroupRepository interface {
	ListAll(organizationID uuid.UUID) ([]domain.RoleGroup, error)
	FindByID(id uuid.UUID, organizationID uuid.UUID) (*domain.RoleGroup, error)
	Create(group domain.RoleGroup) error
	Update(group domain.RoleGroup) error
	Delete(id uuid.UUID, organizationID uuid.UUID) error
	FindRoleIDs(groupID uuid.UUID, organizationID uuid.UUID) ([]uuid.UUID, error)
	ReplaceRoles(groupID uuid.UUID, roleIDs []uuid.UUID, organizationID uuid.UUID) error
	FindGroupsForUser(userID uuid.UUID, organizationID uuid.UUID) ([]domain.RoleGroup, error)
	ReplaceGroupsForUser(userID uuid.UUID, groupIDs []uuid.UUID, organizationID uuid.UUID) error
	EnsureDefaults(organizationID uuid.UUID) error
}

type roleGroupRepository struct {
	db *gorm.DB
}

func NewRoleGroupRepository(db *gorm.DB) RoleGroupRepository {
	return &roleGroupRepository{db: db}
}

func (r *roleGroupRepository) ListAll(organizationID uuid.UUID) ([]domain.RoleGroup, error) {
	var groups []domain.RoleGroup

	if err := r.db.Where("organization_id = ?", organizationID).Order("name ASC").Find(&groups).Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar grupos de permissões", err)
	}

	return groups, nil
}

func (r *roleGroupRepository) FindByID(id uuid.UUID, organizationID uuid.UUID) (*domain.RoleGroup, error) {
	var group domain.RoleGroup

	result := r.db.First(&group, "id = ? AND organization_id = ?", id, organizationID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Grupo de permissões não encontrado", result.Error)
		}

		return nil, apperror.InternalServerError("Erro ao buscar grupo de permissões", result.Error)
	}

	return &group, nil
}

func (r *roleGroupRepository) Create(group domain.RoleGroup) error {
	if err := r.db.Create(&group).Error; err != nil {
		if isUniqueViolation(err) {
			return apperror.BadRequest("Já existe um grupo de permissões com esse nome", err)
		}

		return apperror.InternalServerError("Erro ao criar grupo de permissões", err)
	}

	return nil
}

func (r *roleGroupRepository) Update(group domain.RoleGroup) error {
	if err := r.db.
		Model(&domain.RoleGroup{}).
		Where("id = ? AND organization_id = ?", group.ID, group.OrganizationID).
		Updates(map[string]any{
			"name":        group.Name,
			"description": group.Description,
			"active":      group.Active,
		}).Error; err != nil {
		if isUniqueViolation(err) {
			return apperror.BadRequest("Já existe um grupo de permissões com esse nome", err)
		}

		return apperror.InternalServerError("Erro ao atualizar grupo de permissões", err)
	}

	return nil
}

func (r *roleGroupRepository) Delete(id uuid.UUID, organizationID uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var group domain.RoleGroup
		if err := tx.First(&group, "id = ? AND organization_id = ?", id, organizationID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperror.NotFound("Grupo de permissões não encontrado", err)
			}

			return apperror.InternalServerError("Erro ao buscar grupo de permissões", err)
		}

		if err := tx.Where("group_id = ?", id).Delete(&domain.RoleGroupRole{}).Error; err != nil {
			return apperror.InternalServerError("Erro ao remover roles do grupo", err)
		}

		if err := tx.Where("group_id = ?", id).Delete(&domain.UserRoleGroup{}).Error; err != nil {
			return apperror.InternalServerError("Erro ao remover o grupo dos usuários", err)
		}

		result := tx.Delete(&domain.RoleGroup{}, "id = ? AND organization_id = ?", id, organizationID)
		if result.Error != nil {
			return apperror.InternalServerError("Erro ao excluir grupo de permissões", result.Error)
		}

		if result.RowsAffected == 0 {
			return apperror.NotFound("Grupo de permissões não encontrado", nil)
		}

		return nil
	})
}

func (r *roleGroupRepository) FindRoleIDs(groupID uuid.UUID, organizationID uuid.UUID) ([]uuid.UUID, error) {
	var roleIDs []uuid.UUID

	if err := r.db.
		Model(&domain.RoleGroupRole{}).
		Joins("JOIN role_groups rg ON rg.id = role_group_roles.group_id").
		Where("group_id = ? AND rg.organization_id = ?", groupID, organizationID).
		Pluck("role_id", &roleIDs).
		Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar roles do grupo", err)
	}

	return roleIDs, nil
}

func (r *roleGroupRepository) ReplaceRoles(groupID uuid.UUID, roleIDs []uuid.UUID, organizationID uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("group_id = ?", groupID).Delete(&domain.RoleGroupRole{}).Error; err != nil {
			return apperror.InternalServerError("Erro ao atualizar roles do grupo", err)
		}

		if len(roleIDs) == 0 {
			return nil
		}

		mappings := make([]domain.RoleGroupRole, 0, len(roleIDs))
		for _, roleID := range roleIDs {
			mappings = append(mappings, domain.RoleGroupRole{
				GroupID: groupID,
				RoleID:  roleID,
			})
		}

		if err := tx.Create(&mappings).Error; err != nil {
			return apperror.InternalServerError("Erro ao salvar roles do grupo", err)
		}

		return nil
	})
}

func (r *roleGroupRepository) FindGroupsForUser(userID uuid.UUID, organizationID uuid.UUID) ([]domain.RoleGroup, error) {
	var groups []domain.RoleGroup

	if err := r.db.
		Model(&domain.RoleGroup{}).
		Joins("JOIN user_role_groups urg ON urg.group_id = role_groups.id").
		Where("urg.user_id = ? AND role_groups.organization_id = ?", userID, organizationID).
		Order("role_groups.name ASC").
		Find(&groups).
		Error; err != nil {
		return nil, apperror.InternalServerError("Erro ao listar grupos do usuário", err)
	}

	return groups, nil
}

func (r *roleGroupRepository) ReplaceGroupsForUser(userID uuid.UUID, groupIDs []uuid.UUID, organizationID uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&domain.UserRoleGroup{}).Error; err != nil {
			return apperror.InternalServerError("Erro ao atualizar grupos do usuário", err)
		}

		if len(groupIDs) == 0 {
			return nil
		}

		var validGroupIDs []uuid.UUID
		if err := tx.Model(&domain.RoleGroup{}).
			Where("organization_id = ? AND id IN ?", organizationID, groupIDs).
			Pluck("id", &validGroupIDs).Error; err != nil {
			return apperror.InternalServerError("Erro ao validar grupos do usuário", err)
		}

		mappings := make([]domain.UserRoleGroup, 0, len(validGroupIDs))
		for _, groupID := range validGroupIDs {
			mappings = append(mappings, domain.UserRoleGroup{
				UserID:  userID,
				GroupID: groupID,
			})
		}

		if err := tx.Create(&mappings).Error; err != nil {
			return apperror.InternalServerError("Erro ao salvar grupos do usuário", err)
		}

		return nil
	})
}

type defaultRoleGroup struct {
	Description string
	Roles       []string
}

var defaultRoleGroups = map[string]defaultRoleGroup{
	"Stock Manager": {
		Description: "Acesso completo ao estoque e às categorias",
		Roles: []string{
			"dashboard-read",
			"stock-reader",
			"stock-create",
			"stock-edit",
			"stock-delete",
			"stock-admin",
			"category-read",
			"category-create",
			"category-update",
			"category-delete",
		},
	},
	"Counting Manager": {
		Description: "Acesso completo ao módulo de contagem",
		Roles: []string{
			"dashboard-read",
			"counting-read",
			"counting-create",
			"counting-update",
			"counting-admin",
			"category-read",
		},
	},
	"User Manager": {
		Description: "Acesso ao CRUD de usuários e grupos de permissões",
		Roles: []string{
			"dashboard-read",
			"user-read",
			"user-create",
			"user-update",
			"user-delete",
			"role-group-read",
			"role-group-create",
			"role-group-update",
			"role-group-delete",
		},
	},
	"Global Admin": {
		Description: "Acesso irrestrito a todos os módulos da organização",
		Roles:       []string{"admin", "dashboard-read"},
	},
}

func (r *roleGroupRepository) EnsureDefaults(organizationID uuid.UUID) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for name, definition := range defaultRoleGroups {
			var group domain.RoleGroup

			err := tx.Where("organization_id = ? AND name = ?", organizationID, name).First(&group).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				group = domain.RoleGroup{
					OrganizationID: organizationID,
					Name:           name,
					Description:    definition.Description,
					Active:         true,
				}

				if err := tx.Create(&group).Error; err != nil {
					return apperror.InternalServerError("Erro ao criar grupo de permissões padrão", err)
				}
			} else if err != nil {
				return apperror.InternalServerError("Erro ao buscar grupo de permissões padrão", err)
			}

			var roleIDs []uuid.UUID
			if err := tx.Model(&domain.Roles{}).
				Where("name IN ?", definition.Roles).
				Pluck("id", &roleIDs).Error; err != nil {
				return apperror.InternalServerError("Erro ao buscar roles do grupo padrão", err)
			}

			for _, roleID := range roleIDs {
				mapping := domain.RoleGroupRole{
					GroupID: group.ID,
					RoleID:  roleID,
				}

				if err := tx.Clauses(clause.OnConflict{DoNothing: true}).
					Create(&mapping).Error; err != nil {
					return apperror.InternalServerError("Erro ao salvar roles do grupo padrão", err)
				}
			}
		}

		return nil
	})
}
