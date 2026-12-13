package seeds

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
)

func RolesSeed(db *gorm.DB) error {
	roles := []domain.Roles{
		{
			ID:          uuid.New(),
			Name:        "admin",
			Description: "Acesso as funcionalidades para admin",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "stock-create",
			Description: "Permissão para criar itens no módulo estoque",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "stock-edit",
			Description: "Permissão para editar itens no módulo estoque",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "stock-reader",
			Description: "Permissão para ver itens no módulo estoque",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "stock-admin",
			Description: "Administrador do módulo estoque",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "stock-delete",
			Description: "Permissão para excluir itens do estoque",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "dashboard-read",
			Description: "Permissão para visualizar o dashboard",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "category-read",
			Description: "Permissão para ver categorias",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "category-create",
			Description: "Permissão para criar categorias",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "category-update",
			Description: "Permissão para editar categorias",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "category-delete",
			Description: "Permissão para excluir categorias",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "counting-read",
			Description: "Permissão para ver processos e histórico de contagens",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "counting-create",
			Description: "Permissão para criar processos e inserções individuais",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "counting-update",
			Description: "Permissão para editar, adicionar itens, finalizar e cancelar contagens",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "counting-admin",
			Description: "Administrador do módulo de contagem (pode excluir)",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "user-read",
			Description: "Permissão para ver usuários",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "user-create",
			Description: "Permissão para criar usuários",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "user-update",
			Description: "Permissão para editar usuários e atribuir roles",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "user-delete",
			Description: "Permissão para excluir usuários",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "role-group-read",
			Description: "Permissão para ver grupos de permissões",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "role-group-create",
			Description: "Permissão para criar grupos de permissões",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "role-group-update",
			Description: "Permissão para editar grupos de permissões",
			Active:      true,
		},
		{
			ID:          uuid.New(),
			Name:        "role-group-delete",
			Description: "Permissão para excluir grupos de permissões",
			Active:      true,
		},
	}

	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}},
		DoNothing: true,
	}).Create(&roles).Error
}
