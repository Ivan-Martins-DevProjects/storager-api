package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RoleGroup é um agregador de roles (ex.: "Stock Manager").
type RoleGroup struct {
	ID             uuid.UUID `json:"id" gorm:"type:text;primaryKey"`
	OrganizationID uuid.UUID `json:"organization_id" gorm:"type:text;index;uniqueIndex:idx_role_groups_org_name"`
	Name           string    `json:"name" gorm:"not null;uniqueIndex:idx_role_groups_org_name"`
	Description    string    `json:"description"`
	Active         bool      `json:"active" gorm:"not null;default:true"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (g *RoleGroup) BeforeCreate(tx *gorm.DB) (err error) {
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}

	return
}

type RoleGroupRole struct {
	ID        uuid.UUID `json:"id" gorm:"type:text;primaryKey"`
	GroupID   uuid.UUID `json:"group_id" gorm:"type:text;not null;uniqueIndex:idx_role_group_role"`
	RoleID    uuid.UUID `json:"role_id" gorm:"type:text;not null;uniqueIndex:idx_role_group_role"`
	CreatedAt time.Time `json:"created_at"`
}

func (r *RoleGroupRole) BeforeCreate(tx *gorm.DB) (err error) {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}

	return
}

type UserRoleGroup struct {
	ID        uuid.UUID `json:"id" gorm:"type:text;primaryKey"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:text;not null;uniqueIndex:idx_user_role_group"`
	GroupID   uuid.UUID `json:"group_id" gorm:"type:text;not null;uniqueIndex:idx_user_role_group"`
	CreatedAt time.Time `json:"created_at"`
}

func (u *UserRoleGroup) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}

	return
}
