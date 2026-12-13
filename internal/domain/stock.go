package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StockItem struct {
	ID             uuid.UUID  `json:"id" gorm:"type:text;primaryKey"`
	Name           string     `json:"name" gorm:"not null;uniqueIndex:idx_stock_items_org_name"`
	Description    string     `json:"description"`
	CategoryID     *uuid.UUID `json:"category_id" gorm:"type:text"`
	Category       *Category  `json:"category" gorm:"foreignKey:CategoryID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	Quantity       int        `json:"quantity" gorm:"not null;default:0"`
	CreatedBy      uuid.UUID  `json:"created_by" gorm:"type:text;not null"`
	Active         bool       `json:"active" gorm:"not null"`
	OrganizationID uuid.UUID  `json:"organization_id" gorm:"type:text;index"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (s *StockItem) BeforeCreate(tx *gorm.DB) (err error) {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}

	return
}
