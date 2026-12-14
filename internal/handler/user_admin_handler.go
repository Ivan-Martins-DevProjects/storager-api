package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/service"
)

type UserAdminHandler struct {
	userAdminService service.UserAdminService
}

func NewUserAdminHandler(userAdminService service.UserAdminService) *UserAdminHandler {
	return &UserAdminHandler{
		userAdminService: userAdminService,
	}
}

func (h *UserAdminHandler) List(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.userAdminService.List(
		c.Query("page"),
		c.Query("page_size"),
		c.Query("search"),
		organizationID,
	)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusAccepted, response)
}

func (h *UserAdminHandler) Permissions(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.userAdminService.Permissions(organizationID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *UserAdminHandler) Create(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	var req dto.CreateUserAdminRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.userAdminService.Create(req, organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusCreated)
}

func (h *UserAdminHandler) Update(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	var req dto.UpdateUserAdminRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.userAdminService.Update(c.Param("id"), req, organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *UserAdminHandler) Delete(c *gin.Context) {
	currentUserID, err := userIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	if err := h.userAdminService.Delete(c.Param("id"), currentUserID.String(), organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *UserAdminHandler) ResetTutorials(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	if err := h.userAdminService.ResetTutorials(c.Param("id"), organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *UserAdminHandler) ListGroups(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	response, err := h.userAdminService.ListGroups(organizationID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusAccepted, response)
}

func (h *UserAdminHandler) CreateGroup(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	var req dto.CreateRoleGroupRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.userAdminService.CreateGroup(req, organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusCreated)
}

func (h *UserAdminHandler) UpdateGroup(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	var req dto.UpdateRoleGroupRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.userAdminService.UpdateGroup(c.Param("id"), req, organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *UserAdminHandler) DeleteGroup(c *gin.Context) {
	organizationID, err := organizationIDFromContext(c)
	if err != nil {
		c.Error(err)
		return
	}

	if err := h.userAdminService.DeleteGroup(c.Param("id"), organizationID); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
