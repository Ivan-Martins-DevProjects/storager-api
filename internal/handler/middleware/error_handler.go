package middleware

import (
	"errors"
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err

		var appErr *apperror.AppError

		if errors.As(err, &appErr) {
			log.Printf(
				"[ERRO INTERNO] %s:%d | %v\n",
				appErr.File,
				appErr.Line,
				appErr.Err,
			)

			c.JSON(appErr.StatusCode, gin.H{
				"message": appErr.Message,
			})
			return
		}

		log.Printf(
			"[ERRO DESCONHECIDO] %v\nStackTrace?\n%s",
			err,
			debug.Stack(),
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Erro interno do servidor",
		})
	}
}
