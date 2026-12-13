package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/token"
)

func tokenFromContext(c *gin.Context) (*token.JwtToken, error) {
	value, exists := c.Get("access_token")
	if !exists {
		return nil, apperror.Unauthorized("Token inválido", nil)
	}

	parsed, ok := value.(*token.JwtToken)
	if !ok {
		return nil, apperror.Unauthorized("Tipo de token inválido", nil)
	}

	return parsed, nil
}

func userIDFromContext(c *gin.Context) (uuid.UUID, error) {
	parsed, err := tokenFromContext(c)
	if err != nil {
		return uuid.Nil, err
	}

	id, err := uuid.Parse(parsed.UserID)
	if err != nil {
		return uuid.Nil, apperror.Unauthorized("Usuário inválido no token", err)
	}

	return id, nil
}

func organizationIDFromContext(c *gin.Context) (uuid.UUID, error) {
	parsed, err := tokenFromContext(c)
	if err != nil {
		return uuid.Nil, err
	}

	id, err := uuid.Parse(parsed.OrganizationID)
	if err != nil {
		return uuid.Nil, apperror.Unauthorized("Organização inválida no token", err)
	}

	return id, nil
}
