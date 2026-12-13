package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MessageStatus string

const (
	MessageStatusPending   MessageStatus = "pending"
	MessageStatusCompleted MessageStatus = "completed"
	MessageStatusError     MessageStatus = "error"
)

// Message é o registro persistido de um e-mail antes do envio. Ele guarda
// tudo o que o provedor precisa para enviar e o resultado da tentativa.
type Message struct {
	ID             uuid.UUID     `json:"id" gorm:"type:uuid;primaryKey"`
	UserID         *uuid.UUID    `json:"user_id" gorm:"type:uuid;index"`
	OrganizationID *uuid.UUID    `json:"organization_id" gorm:"type:uuid;index"`
	ToEmail        string        `json:"to_email" gorm:"not null"`
	ToName         string        `json:"to_name"`
	Subject        string        `json:"subject" gorm:"not null"`
	HTMLContent    string        `json:"html_content" gorm:"type:text;not null"`
	TextContent    string        `json:"text_content" gorm:"type:text"`
	Status         MessageStatus `json:"status" gorm:"type:text;not null;default:pending;index"`
	ErrorMessage   string        `json:"error_message" gorm:"type:text"`
	SentAt         *time.Time    `json:"sent_at"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

func (m *Message) BeforeCreate(tx *gorm.DB) (err error) {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}

	if m.Status == "" {
		m.Status = MessageStatusPending
	}

	return
}
