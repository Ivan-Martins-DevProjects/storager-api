package dto

import (
	"fmt"

	queryfilter "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/query_filter"
)

type StockProductFilterDTO struct {
	StartDate   string `form:"start_date"`
	EndDate     string `form:"end_date"`
	MinQuantity *int   `form:"min_quantity"`
	MaxQuantity *int   `form:"max_quantity"`

	Page     int `form:"page,default=1"`
	PageSize int `form:"page_size,default=10"`
}

func (dto *StockProductFilterDTO) ToFilters() ([]queryfilter.Filter, error) {
	filters := make([]queryfilter.Filter, 0)

	if dto.StartDate != "" {
		filters = append(filters, queryfilter.Filter{
			Field:    "created_at",
			Operator: queryfilter.GreaterEqual,
			Value:    dto.StartDate,
		})
	}

	if dto.EndDate != "" {
		filters = append(filters, queryfilter.Filter{
			Field:    "created_at",
			Operator: queryfilter.LessThan,
			Value:    dto.EndDate,
		})
	}

	if dto.MinQuantity != nil {
		filters = append(filters, queryfilter.Filter{
			Field:    "quantity",
			Operator: queryfilter.GreaterEqual,
			Value:    fmt.Sprintf("%d", *dto.MinQuantity),
		})
	}

	if dto.MaxQuantity != nil {
		filters = append(filters, queryfilter.Filter{
			Field:    "quantity",
			Operator: queryfilter.LessEqual,
			Value:    fmt.Sprintf("%d", *dto.MaxQuantity),
		})
	}

	return filters, nil
}
