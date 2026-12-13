package middleware

import (
	"log"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/token"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

type RoleHandler struct {
	hashSecret []byte
	roleRepo   repository.RoleRepository
}

func NewRoleHandler(hashSecret []byte, roleRepo repository.RoleRepository) *RoleHandler {
	return &RoleHandler{
		hashSecret: hashSecret,
		roleRepo:   roleRepo,
	}
}

func (h *RoleHandler) Handle(roleName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		cookieToken, err := c.Cookie("access_token")
		if err != nil {
			log.Printf("[ERRO AO OBTER TOKEN] %v", err)

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Token inválido",
			})
			return
		}

		parsedToken, err := token.DecodeToken(cookieToken, h.hashSecret)
		if err != nil {
			log.Printf("[ERRO AO DECODIFICAR TOKEN] %v", err)

			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Token inválido",
			})
			return
		}

		roleID, err := h.roleRepo.FindByName(roleName)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"message": "Role inválida",
			})
			return
		}

		adminRoleID, err := h.roleRepo.FindByName("admin")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"message": "Role de administrador não encontrada",
			})
			return
		}

		hasPermission := slices.Contains(parsedToken.Roles, roleID)
		isAdmin := slices.Contains(parsedToken.Roles, adminRoleID)

		if !hasPermission && !isAdmin {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"message": "Você não possui permissão para acessar este recurso",
			})
			return
		}

		c.Set("access_token", parsedToken)
		c.Set("organization_id", parsedToken.OrganizationID)
		c.Next()
	}
}
