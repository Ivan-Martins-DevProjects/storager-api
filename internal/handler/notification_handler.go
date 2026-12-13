package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/service"
)

type NotificationHandler struct {
	notificationService *service.NotificationService
}

func NewNotificationHandler(notificationService *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{
		notificationService: notificationService,
	}
}

func (h *NotificationHandler) GetSettings(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.notificationService.GetSettings(organizationID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *NotificationHandler) ListUsers(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.notificationService.ListUsers(
		c.Query("page"),
		c.Query("page_size"),
		c.Query("search"),
		organizationID,
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *NotificationHandler) UpdateSettings(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	var request dto.UpdateNotificationSettingsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.notificationService.UpdateSettings(organizationID, request); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
