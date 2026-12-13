package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	TutorialStatusPending   = "pending"
	TutorialStatusCompleted = "completed"
)

const (
	TutorialDashboard      = "dashboard"
	TutorialStock          = "stock"
	TutorialStockItem      = "stock-item"
	TutorialCounting       = "counting"
	TutorialCountingFlow   = "counting-flow"
	TutorialHistory        = "history"
	TutorialUsers          = "users"
	TutorialUserCreate     = "user-create"
	TutorialGroupCreate    = "group-create"
	TutorialCategories     = "categories"
	TutorialCategoryCreate = "category-create"
	TutorialNotifications  = "notifications"
)

type Tutorial struct {
	ID          string    `json:"id" gorm:"type:text;primaryKey"`
	UserID      uuid.UUID `json:"user_id" gorm:"type:text;primaryKey"`
	Description string    `json:"description" gorm:"not null"`
	Status      string    `json:"status" gorm:"not null;default:pending"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TutorialDefinition struct {
	ID          string
	Description string
}

// TutorialCatalog define os tutoriais guiados disponíveis na plataforma.
// A ordem aqui é a ordem sugerida para exibição.
var TutorialCatalog = []TutorialDefinition{
	{
		ID:          TutorialDashboard,
		Description: "Visão geral do dashboard, seus indicadores e os demais menus da plataforma.",
	},
	{
		ID:          TutorialStock,
		Description: "Cadastro de itens no estoque e os efeitos de excluir um item.",
	},
	{
		ID:          TutorialStockItem,
		Description: "Indicadores, filtros e histórico de movimentações de um item do estoque.",
	},
	{
		ID:          TutorialCounting,
		Description: "Indicadores da contagem, transação individual e processos de contagem.",
	},
	{
		ID:          TutorialCountingFlow,
		Description: "Passo a passo para realizar uma transação individual e um processo de contagem.",
	},
	{
		ID:          TutorialHistory,
		Description: "Navegação pelo histórico de movimentações e contagens da plataforma.",
	},
	{
		ID:          TutorialUsers,
		Description: "Cadastro de usuários e grupos de permissões.",
	},
	{
		ID:          TutorialUserCreate,
		Description: "Passo a passo para cadastrar um usuário e vincular grupos de permissões.",
	},
	{
		ID:          TutorialGroupCreate,
		Description: "Passo a passo para criar um grupo de permissões e associar recursos.",
	},
	{
		ID:          TutorialCategories,
		Description: "Cadastro e manutenção das categorias de itens.",
	},
	{
		ID:          TutorialCategoryCreate,
		Description: "Passo a passo para cadastrar uma nova categoria de itens.",
	},
	{
		ID:          TutorialNotifications,
		Description: "Cadastro e funcionamento das notificações por e-mail.",
	},
}

func IsKnownTutorial(id string) bool {
	for _, definition := range TutorialCatalog {
		if definition.ID == id {
			return true
		}
	}

	return false
}

func TutorialDescription(id string) string {
	for _, definition := range TutorialCatalog {
		if definition.ID == id {
			return definition.Description
		}
	}

	return ""
}
