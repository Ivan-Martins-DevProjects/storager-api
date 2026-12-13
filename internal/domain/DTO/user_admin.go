package dto

import "github.com/google/uuid"

type CreateUserAdminRequest struct {
	Name     string      `json:"name" binding:"required,min=3,max=50"`
	Email    string      `json:"email" binding:"required,email"`
	Password string      `json:"password" binding:"required,min=8"`
	Active   *bool       `json:"active"`
	RoleIDs  []uuid.UUID `json:"role_ids"`
	GroupIDs []uuid.UUID `json:"group_ids"`
}

type UpdateUserAdminRequest struct {
	Name     string      `json:"name" binding:"required,min=3,max=50"`
	Email    string      `json:"email" binding:"required,email"`
	Password string      `json:"password" binding:"omitempty,min=8"`
	Active   *bool       `json:"active"`
	RoleIDs  []uuid.UUID `json:"role_ids"`
	GroupIDs []uuid.UUID `json:"group_ids"`
}

type CreateRoleGroupRequest struct {
	Name        string      `json:"name" binding:"required,min=3,max=80"`
	Description string      `json:"description"`
	Active      *bool       `json:"active"`
	RoleIDs     []uuid.UUID `json:"role_ids"`
}

type UpdateRoleGroupRequest struct {
	Name        string      `json:"name" binding:"required,min=3,max=80"`
	Description string      `json:"description"`
	Active      *bool       `json:"active"`
	RoleIDs     []uuid.UUID `json:"role_ids"`
}
