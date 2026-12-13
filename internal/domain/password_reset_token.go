package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PasswordResetTokenTTL define por quanto tempo o link enviado por e-mail
// continua válido.
const PasswordResetTokenTTL = 15 * time.Minute

// PasswordResetToken guarda apenas o hash do token entregue ao usuário. O
// token em texto puro existe somente no link enviado por e-mail.
type PasswordResetToken struct {
	ID             uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey"`
	UserID         uuid.UUID  `json:"user_id" gorm:"type:uuid;not null;index"`
	OrganizationID uuid.UUID  `json:"organization_id" gorm:"type:uuid;not null"`
	TokenHash      string     `json:"-" gorm:"not null;uniqueIndex"`
	ExpiresAt      time.Time  `json:"expires_at" gorm:"not null;index"`
	UsedAt         *time.Time `json:"used_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

func (t *PasswordResetToken) BeforeCreate(tx *gorm.DB) (err error) {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}

	return
}
