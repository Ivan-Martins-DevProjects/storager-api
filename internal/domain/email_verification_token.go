package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// EmailVerificationTokenTTL define por quanto tempo o link de confirmação
// enviado no cadastro continua válido.
const EmailVerificationTokenTTL = 24 * time.Hour

// EmailVerificationToken guarda apenas o hash do token entregue ao usuário.
type EmailVerificationToken struct {
	ID             uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey"`
	UserID         uuid.UUID  `json:"user_id" gorm:"type:uuid;not null;index"`
	OrganizationID uuid.UUID  `json:"organization_id" gorm:"type:uuid;not null"`
	TokenHash      string     `json:"-" gorm:"not null;uniqueIndex"`
	ExpiresAt      time.Time  `json:"expires_at" gorm:"not null;index"`
	UsedAt         *time.Time `json:"used_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

func (t *EmailVerificationToken) BeforeCreate(tx *gorm.DB) (err error) {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}

	return
}
