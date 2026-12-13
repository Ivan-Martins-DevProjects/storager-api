package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Category classifica os itens de estoque e é usada nas contagens e inserções individuais.
type Category struct {
	ID             uuid.UUID `json:"id" gorm:"type:text;primaryKey"`
	Name           string    `json:"name" gorm:"not null;uniqueIndex:idx_categories_org_name"`
	Description    string    `json:"description"`
	Active         bool      `json:"active" gorm:"not null;default:true"`
	CreatedBy      uuid.UUID `json:"created_by" gorm:"type:text;not null"`
	OrganizationID uuid.UUID `json:"organization_id" gorm:"type:text;index;uniqueIndex:idx_categories_org_name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (c *Category) BeforeCreate(tx *gorm.DB) (err error) {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}

	return
}
