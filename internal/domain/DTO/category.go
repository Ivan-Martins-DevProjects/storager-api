package dto

import "github.com/google/uuid"

type CreateCategoryRequest struct {
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description"`
	Active      *bool     `json:"active"`
	CreatedBy   uuid.UUID `json:"-"`
}

type UpdateCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Active      *bool  `json:"active"`
}
