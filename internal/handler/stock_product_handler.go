package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/service"
)

type StockProductHandler struct {
	stockProductService service.StockProductService
}

func NewStockProductHandler(stockProductService service.StockProductService) *StockProductHandler {
	return &StockProductHandler{
		stockProductService: stockProductService,
	}
}

func (s *StockProductHandler) GetAllProducts(c *gin.Context) {
	pageQuery := c.Query("page")
	pageSizeQuery := c.Query("page_size")
	idQuery := c.Query("id")

	var params dto.StockProductFilterDTO
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
	}

	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	filters, err := params.ToFilters()
	if err != nil {
		c.Error(err)
		return
	}

	response, err := s.stockProductService.ListAllStockProducts(pageQuery, pageSizeQuery, idQuery, filters, organizationID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusAccepted, response)
}
