package dto

import "github.com/google/uuid"

type CreateStockItemRequest struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	CategoryID  *uuid.UUID `json:"category_id"`
	CreatedBy   uuid.UUID  `json:"-"`
}

type UpdateStockItemRequest struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	CategoryID  *uuid.UUID `json:"category_id"`
	Active      *bool      `json:"active"`
}
