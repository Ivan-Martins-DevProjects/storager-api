package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/token"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/service"
)

type StockHandler struct {
	stockService service.StockService
}

func NewStockHandler(stockService service.StockService) *StockHandler {
	return &StockHandler{
		stockService: stockService,
	}
}

func (s *StockHandler) GetAllItems(c *gin.Context) {
	pageQuery := c.Query("page")
	pageSizeQuery := c.Query("page_size")
	categoryIDQuery := c.Query("category_id")

	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := s.stockService.ListAllStockItems(pageQuery, pageSizeQuery, categoryIDQuery, organizationID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusAccepted, response)
}

func (s *StockHandler) CreateStockItem(c *gin.Context) {
	var req dto.CreateStockItemRequest

	tk, exists := c.Get("access_token")
	if !exists {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": apperror.BadRequest("Token inválido", nil),
		})
		return
	}

	parsedToken, ok := tk.(*token.JwtToken)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Tipo de token inválido",
		})
		return
	}

	userId, err := uuid.Parse(parsedToken.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Tipo de userId inválido",
		})
		return
	}

	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	req.CreatedBy = userId

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := s.stockService.CreateStockItem(req, organizationID); err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, nil)
}

func (s *StockHandler) UpdateStockItem(c *gin.Context) {
	id := c.Param("id")

	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	var req dto.UpdateStockItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := s.stockService.UpdateStockItem(id, req, organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (s *StockHandler) DeleteStockItem(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	if err := s.stockService.DeleteStockItem(c.Param("id"), organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
