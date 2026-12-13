package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/service"
)

type CountingHandler struct {
	countingService service.CountingService
}

func NewCountingHandler(countingService service.CountingService) *CountingHandler {
	return &CountingHandler{
		countingService: countingService,
	}
}

func (h *CountingHandler) ListProcesses(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.countingService.ListProcesses(
		c.Query("page"),
		c.Query("page_size"),
		c.Query("status"),
		c.Query("start_date"),
		c.Query("end_date"),
		organizationID,
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusAccepted, response)
}

func (h *CountingHandler) GetProcess(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.countingService.GetProcess(c.Param("id"), organizationID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *CountingHandler) CreateProcess(c *gin.Context) {
	var req dto.CreateCountingProcessRequest

	userID, err := userIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	req.UserID = userID

	if err := h.countingService.CreateProcess(req, organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusCreated)
}

func (h *CountingHandler) UpdateProcess(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	var req dto.UpdateCountingProcessRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.countingService.UpdateProcess(c.Param("id"), req, organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CountingHandler) CancelProcess(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	if err := h.countingService.CancelProcess(c.Param("id"), organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CountingHandler) FinalizeProcess(c *gin.Context) {
	userID, err := userIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	if err := h.countingService.FinalizeProcess(c.Param("id"), userID, organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CountingHandler) DeleteProcess(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	if err := h.countingService.DeleteProcess(c.Param("id"), organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CountingHandler) ListProcessItems(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.countingService.ListProcessItems(
		c.Param("id"),
		c.Query("page"),
		c.Query("page_size"),
		organizationID,
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusAccepted, response)
}

func (h *CountingHandler) AddProcessItem(c *gin.Context) {
	var req dto.AddCountingItemRequest

	userID, err := userIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	req.UserID = userID

	if err := h.countingService.AddProcessItem(c.Param("id"), req, organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusCreated)
}

func (h *CountingHandler) DeleteProcessItem(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	if err := h.countingService.DeleteProcessItem(c.Param("id"), c.Param("itemId"), organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *CountingHandler) ListStockItems(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.countingService.ListStockItems(
		c.Query("page"),
		c.Query("page_size"),
		c.Query("category_id"),
		c.Query("search"),
		organizationID,
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusAccepted, response)
}

func (h *CountingHandler) GetStockItemDetail(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.countingService.GetStockItemDetail(
		c.Param("id"),
		c.Query("page"),
		c.Query("page_size"),
		c.Query("start_date"),
		c.Query("end_date"),
		organizationID,
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *CountingHandler) CreateIndividualEntry(c *gin.Context) {
	var req dto.CreateIndividualEntryRequest

	userID, err := userIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	req.UserID = userID

	if err := h.countingService.CreateIndividualEntry(req, organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusCreated)
}

func (h *CountingHandler) ListIndividualEntries(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.countingService.ListIndividualEntries(
		c.Query("page"),
		c.Query("page_size"),
		c.Query("start_date"),
		c.Query("end_date"),
		c.Query("item_name"),
		c.Query("category_id"),
		c.Query("direction"),
		c.Query("user_name"),
		organizationID,
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusAccepted, response)
}

func (h *CountingHandler) ListFinalizedItems(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.countingService.ListFinalizedItems(
		c.Query("page"),
		c.Query("page_size"),
		c.Query("start_date"),
		c.Query("end_date"),
		c.Query("item_name"),
		c.Query("category_id"),
		c.Query("direction"),
		c.Query("user_name"),
		c.Query("process_name"),
		organizationID,
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusAccepted, response)
}
