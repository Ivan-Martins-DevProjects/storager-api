package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StockProduct struct {
	ID   uuid.UUID `json:"id" gorm:"type:text;primaryKey"`
	Name string    `json:"name" gorm:"not null;uniqueIndex:idx_stock_products_org_name"`

	StockItemID uuid.UUID `json:"stock_item_id" gorm:"type:text;not null"`
	StockItem   StockItem `json:"stock_item" gorm:"foreignKey:StockItemID;references:ID;constraint:OnDelete:CASCADE"`

	LastCount time.Time `json:"last_count"`

	CreatedBy      uuid.UUID `json:"created_by" gorm:"type:text;not null"`
	OrganizationID uuid.UUID `json:"organization_id" gorm:"type:text;index;uniqueIndex:idx_stock_products_org_name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (s *StockProduct) BeforeCreate(tx *gorm.DB) (err error) {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}

	return
}
