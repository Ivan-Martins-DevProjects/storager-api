package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type NotificationType string

const (
	NotificationProcessEntry NotificationType = "process_entry"
	NotificationProcessExit  NotificationType = "process_exit"
	NotificationItemEntry    NotificationType = "item_entry"
	NotificationItemExit     NotificationType = "item_exit"
)

var notificationTypeLabels = map[NotificationType]string{
	NotificationProcessEntry: "Processo de entrada finalizado",
	NotificationProcessExit:  "Processo de saída finalizado",
	NotificationItemEntry:    "Entrada de item",
	NotificationItemExit:     "Retirada de item",
}

var notificationTypeOrder = []NotificationType{
	NotificationProcessEntry,
	NotificationProcessExit,
	NotificationItemEntry,
	NotificationItemExit,
}

func NotificationTypes() []NotificationType {
	return notificationTypeOrder
}

func (t NotificationType) Label() string {
	return notificationTypeLabels[t]
}

func (t NotificationType) IsValid() bool {
	_, exists := notificationTypeLabels[t]

	return exists
}

// NotificationPreference define quais usuários recebem cada tipo de
// notificação dentro de uma organização.
type NotificationPreference struct {
	ID             uuid.UUID        `json:"id" gorm:"type:uuid;primaryKey"`
	OrganizationID uuid.UUID        `json:"organization_id" gorm:"type:uuid;not null;index:idx_notification_preferences_org_user_type,unique"`
	UserID         uuid.UUID        `json:"user_id" gorm:"type:uuid;not null;index:idx_notification_preferences_org_user_type,unique"`
	Type           NotificationType `json:"type" gorm:"type:text;not null;index:idx_notification_preferences_org_user_type,unique"`
	CreatedAt      time.Time        `json:"created_at"`
}

func (p *NotificationPreference) BeforeCreate(tx *gorm.DB) (err error) {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}

	return
}
