package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	token, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.SetCookie(
		"access_token",
		token.GetValue(),
		3600*8,
		"/",
		"",
		false,
		true,
	)

	c.Status(http.StatusAccepted)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetCookie(
		"access_token",
		"",
		-1,
		"/",
		"",
		false,
		true,
	)

	// Remove também o cookie legado que era emitido com Domain=localhost.
	c.SetCookie(
		"access_token",
		"",
		-1,
		"/",
		"localhost",
		false,
		true,
	)

	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) Me(c *gin.Context) {
	cookieToken, err := c.Cookie("access_token")
	if err != nil {
		c.Error(apperror.Unauthorized("Token inválido", err))
		return
	}

	response, err := h.authService.Me(cookieToken)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response)
}

// CompleteTutorial registra que o usuário concluiu (ou pulou) um tutorial
// específico. O cookie é reemitido com a lista de tutoriais concluídos para
// que o frontend não volte a exibir aquele guia nesta sessão.
func (h *AuthHandler) CompleteTutorial(c *gin.Context) {
	tutorialID := c.Param("id")

	cookieToken, err := c.Cookie("access_token")
	if err != nil {
		c.Error(apperror.Unauthorized("Token inválido", err))
		return
	}

	updatedToken, err := h.authService.CompleteTutorial(cookieToken, tutorialID)
	if err != nil {
		c.Error(err)
		return
	}

	c.SetCookie(
		"access_token",
		updatedToken.GetValue(),
		3600*8,
		"/",
		"",
		false,
		true,
	)

	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var request dto.ForgotPasswordRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.authService.ForgotPassword(request.Email); err != nil {
		c.Error(err)
		return
	}

	// Resposta idêntica para contas existentes e inexistentes.
	c.Status(http.StatusAccepted)
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var request dto.ResetPasswordRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.authService.ResetPassword(request.Token, request.Password); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) CreateUser(c *gin.Context) {
	var request dto.RegisterOrganizationRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest(
			"Dados incorretos",
			err,
		))
		return
	}

	response, err := h.authService.RegisterOrganization(request)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, response)
}

func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	var request dto.VerifyEmailRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.authService.VerifyEmail(request.Token); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) ResendVerification(c *gin.Context) {
	var request dto.ResendVerificationRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.Error(apperror.BadRequest("Dados incorretos", err))
		return
	}

	if err := h.authService.ResendVerificationEmail(request.Email); err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusAccepted)
}
