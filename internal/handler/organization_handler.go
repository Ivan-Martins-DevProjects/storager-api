package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/service"
)

type OrganizationHandler struct {
	organizationService service.OrganizationService
}

func NewOrganizationHandler(organizationService service.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{
		organizationService: organizationService,
	}
}

func (h *OrganizationHandler) Get(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.organizationService.Get(organizationID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *OrganizationHandler) Update(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	var req dto.UpdateOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.organizationService.Update(organizationID, req); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *OrganizationHandler) Delete(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	userID, err := userIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	var req dto.DeleteOrganizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.organizationService.Delete(organizationID, userID, req); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
