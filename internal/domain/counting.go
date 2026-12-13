package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CountingStatus string

const (
	CountingStatusActive    CountingStatus = "active"
	CountingStatusFinalized CountingStatus = "finalized"
	CountingStatusCancelled CountingStatus = "cancelled"
)

// MovementDirection define se uma movimentação soma ou subtrai do estoque.
type MovementDirection string

const (
	MovementEntry MovementDirection = "entry"
	MovementExit  MovementDirection = "exit"
)

// CountingProcess controla o status básico de uma contagem.
type CountingProcess struct {
	ID             uuid.UUID         `json:"id" gorm:"type:text;primaryKey"`
	OrganizationID uuid.UUID         `json:"organization_id" gorm:"type:text;index"`
	Name           string            `json:"name" gorm:"not null"`
	Description    string            `json:"description"`
	UserID         uuid.UUID         `json:"user_id" gorm:"type:text;not null"`
	Status         CountingStatus    `json:"status" gorm:"type:text;not null;default:active"`
	Direction      MovementDirection `json:"direction" gorm:"type:text;not null;default:entry"`
	StartedAt      *time.Time        `json:"start_date"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	FinalizedAt    *time.Time        `json:"finalized_at"`
	CancelledAt    *time.Time        `json:"cancelled_at"`
	Items          []CountingItem    `json:"items,omitempty" gorm:"foreignKey:ProcessID;constraint:OnDelete:CASCADE"`
}

func (p *CountingProcess) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}

	if p.Direction == "" {
		p.Direction = MovementEntry
	}

	return
}

// CountingItem é um item contado dentro de um processo. Só entra no estoque ao finalizar.
type CountingItem struct {
	ID             uuid.UUID         `json:"id" gorm:"type:text;primaryKey"`
	OrganizationID uuid.UUID         `json:"organization_id" gorm:"type:text;index"`
	ProcessID      uuid.UUID         `json:"process_id" gorm:"type:text;not null;index"`
	StockItemID    uuid.UUID         `json:"stock_item_id" gorm:"type:text;not null"`
	ItemName       string            `json:"item_name" gorm:"not null"`
	CategoryID     *uuid.UUID        `json:"category_id" gorm:"type:text"`
	CategoryName   string            `json:"category_name"`
	Direction      MovementDirection `json:"direction" gorm:"type:text;not null;default:entry"`
	Quantity       int               `json:"quantity" gorm:"not null"`
	UserID         uuid.UUID         `json:"user_id" gorm:"column:user_id;type:text;not null"`
	UserName       string            `json:"user_name"`
	CountedAt      time.Time         `json:"counted_at" gorm:"not null"`
	CreatedAt      time.Time         `json:"created_at"`
}

func (i *CountingItem) BeforeCreate(tx *gorm.DB) (err error) {
	if i.ID == uuid.Nil {
		i.ID = uuid.New()
	}

	if i.Direction == "" {
		i.Direction = MovementEntry
	}

	return
}

// FinalizedCountingItem é a tabela agregadora, imutável, dos itens de processos já finalizados.
type FinalizedCountingItem struct {
	ID             uuid.UUID         `json:"id" gorm:"type:text;primaryKey"`
	OrganizationID uuid.UUID         `json:"organization_id" gorm:"type:text;index"`
	ProcessID      uuid.UUID         `json:"process_id" gorm:"type:text;not null;index"`
	ProcessName    string            `json:"process_name" gorm:"not null"`
	StockItemID    uuid.UUID         `json:"stock_item_id" gorm:"type:text;not null"`
	ItemName       string            `json:"item_name" gorm:"not null"`
	CategoryID     *uuid.UUID        `json:"category_id" gorm:"type:text"`
	CategoryName   string            `json:"category_name"`
	Direction      MovementDirection `json:"direction" gorm:"type:text;not null;default:entry"`
	Quantity       int               `json:"quantity" gorm:"not null"`
	UserID         uuid.UUID         `json:"user_id" gorm:"column:user_id;type:text;not null"`
	UserName       string            `json:"user_name"`
	CountedAt      time.Time         `json:"counted_at" gorm:"not null"`
	FinalizedBy    uuid.UUID         `json:"finalized_by" gorm:"type:text;not null"`
	FinalizedAt    time.Time         `json:"finalized_at" gorm:"not null"`
	CreatedAt      time.Time         `json:"created_at"`
}

func (f *FinalizedCountingItem) BeforeCreate(tx *gorm.DB) (err error) {
	if f.ID == uuid.Nil {
		f.ID = uuid.New()
	}

	if f.Direction == "" {
		f.Direction = MovementEntry
	}

	return
}

// IndividualEntry registra uma inserção/retirada individual no estoque. Nunca é excluída.
type IndividualEntry struct {
	ID             uuid.UUID         `json:"id" gorm:"type:text;primaryKey"`
	OrganizationID uuid.UUID         `json:"organization_id" gorm:"type:text;index"`
	StockItemID    uuid.UUID         `json:"stock_item_id" gorm:"type:text;not null"`
	ItemName       string            `json:"item_name" gorm:"not null"`
	CategoryID     *uuid.UUID        `json:"category_id" gorm:"type:text"`
	CategoryName   string            `json:"category_name"`
	Direction      MovementDirection `json:"direction" gorm:"type:text;not null;default:entry"`
	Quantity       int               `json:"quantity" gorm:"not null"`
	EntryDate      time.Time         `json:"date" gorm:"not null"`
	UserID         uuid.UUID         `json:"user_id" gorm:"column:user_id;type:text;not null"`
	UserName       string            `json:"user_name"`
	CreatedAt      time.Time         `json:"created_at"`
}

func (e *IndividualEntry) BeforeCreate(tx *gorm.DB) (err error) {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}

	if e.Direction == "" {
		e.Direction = MovementEntry
	}

	return
}

// StockMovement é a conta corrente do item de estoque. Cada entrada ou saída
// gera uma linha com o saldo apurado após a movimentação.
type StockMovement struct {
	ID             uuid.UUID         `json:"id" gorm:"type:text;primaryKey"`
	OrganizationID uuid.UUID         `json:"organization_id" gorm:"type:text;index"`
	Source         string            `json:"source" gorm:"type:text;not null"` // individual | process
	StockItemID    uuid.UUID         `json:"stock_item_id" gorm:"type:text;not null;index"`
	ItemName       string            `json:"item_name" gorm:"not null"`
	CategoryID     *uuid.UUID        `json:"category_id" gorm:"type:text"`
	CategoryName   string            `json:"category_name"`
	Direction      MovementDirection `json:"direction" gorm:"type:text;not null;default:entry"`
	Quantity       int               `json:"quantity" gorm:"not null"`
	BalanceAfter   int               `json:"balance_after" gorm:"not null"`
	Date           time.Time         `json:"date" gorm:"not null;index"`
	UserID         uuid.UUID         `json:"user_id" gorm:"column:user_id;type:text;not null"`
	UserName       string            `json:"user_name"`
	ProcessID      *uuid.UUID        `json:"process_id,omitempty" gorm:"type:text"`
	ProcessName    string            `json:"process_name,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
}

func (m *StockMovement) BeforeCreate(tx *gorm.DB) (err error) {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}

	if m.Direction == "" {
		m.Direction = MovementEntry
	}

	return
}

// SignedQuantity devolve a quantidade com o sinal da direção.
func SignedQuantity(direction MovementDirection, quantity int) int {
	if direction == MovementExit {
		return -quantity
	}

	return quantity
}
