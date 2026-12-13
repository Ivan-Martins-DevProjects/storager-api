package dto

import "github.com/google/uuid"

type CreateCountingProcessRequest struct {
	Name        string    `json:"name" binding:"required"`
	Description string    `json:"description"`
	StartDate   string    `json:"start_date"`
	Direction   string    `json:"direction"`
	UserID      uuid.UUID `json:"-"`
}

type UpdateCountingProcessRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	StartDate   string `json:"start_date"`
	Direction   string `json:"direction"`
}

type AddCountingItemRequest struct {
	StockItemID string    `json:"stock_item_id"`
	ItemName    string    `json:"item_name"`
	CategoryID  string    `json:"category_id"`
	Direction   string    `json:"direction"`
	Quantity    int       `json:"quantity" binding:"required,min=1"`
	Date        string    `json:"date"`
	UserID      uuid.UUID `json:"-"`
}

type CreateIndividualEntryRequest struct {
	StockItemID string    `json:"stock_item_id"`
	ItemName    string    `json:"item_name"`
	CategoryID  string    `json:"category_id"`
	Direction   string    `json:"direction"`
	Quantity    int       `json:"quantity" binding:"required,min=1"`
	Date        string    `json:"date"`
	UserID      uuid.UUID `json:"-"`
}
