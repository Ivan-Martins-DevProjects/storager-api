package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID                uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	Name              string         `json:"name" binding:"required" gorm:"not null"`
	Email             string         `json:"email" binding:"required" gorm:"not null;unique"`
	Password          string         `json:"-" binding:"required" gorm:"not null"`
	Active            bool           `json:"active" binding:"required" gorm:"default:true;not null" `
	EmailVerified     bool           `json:"email_verified" gorm:"not null;default:false"`
	TutorialCompleted bool           `json:"tutorial_completed" gorm:"not null;default:false"`
	OrganizationID    uuid.UUID      `json:"organization_id" gorm:"type:text;index"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `json:"-" gorm:"index"`
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}

	return
}
