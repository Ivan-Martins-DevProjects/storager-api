package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
)

type JwtToken struct {
	UserID             string
	OrganizationID     string
	Roles              []uuid.UUID
	TutorialCompleted  bool
	CompletedTutorials []string
	Value              string
	Exp                int64
	Method             string
}

type jwtClaims struct {
	UserID             string      `json:"user_id"`
	OrganizationID     string      `json:"organization_id"`
	Roles              []uuid.UUID `json:"roles"`
	TutorialCompleted  bool        `json:"tutorial_completed"`
	CompletedTutorials []string    `json:"completed_tutorials"`
	jwt.RegisteredClaims
}

func NewJwtToken(
	userID, organizationID, method string,
	exp int64,
	roles []uuid.UUID,
	tutorialCompleted bool,
	completedTutorials []string,
) *JwtToken {
	return &JwtToken{
		UserID:             userID,
		OrganizationID:     organizationID,
		Roles:              roles,
		TutorialCompleted:  tutorialCompleted,
		CompletedTutorials: completedTutorials,
		Exp:                exp,
		Method:             method,
	}
}

func (j *JwtToken) GetUserID() string {
	return j.UserID
}

func (j *JwtToken) GetValue() string {
	return j.Value
}

func (j *JwtToken) GetOrganizationID() string {
	return j.OrganizationID
}

func (j *JwtToken) GenerateToken(secret []byte) error {
	methods := map[string]jwt.SigningMethod{
		"HS256": jwt.SigningMethodHS256,
	}

	actualMethod, exists := methods[j.Method]

	if !exists {
		message := fmt.Sprintf("Método não disponível para utilização: %s", j.Method)
		return apperror.InternalServerError(message, nil)
	}

	token := jwt.NewWithClaims(actualMethod, j.generateClaims())

	tokenString, err := token.SignedString(secret)
	if err != nil {
		return apperror.InternalServerError("Erro ao gerar token de autenticação", err)
	}

	j.Value = tokenString

	return nil
}

func (j *JwtToken) generateClaims() jwtClaims {
	return jwtClaims{
		UserID:             j.UserID,
		OrganizationID:     j.OrganizationID,
		Roles:              j.Roles,
		TutorialCompleted:  j.TutorialCompleted,
		CompletedTutorials: j.CompletedTutorials,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Unix(j.Exp, 0)),
		},
	}
}

func DecodeToken(tokenString string, secret []byte) (*JwtToken, error) {
	claims := &jwtClaims{}

	parsedToken, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("algoritmo não permitido")
			}

			return secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
	)

	if err != nil {
		return nil, apperror.Unauthorized("Token inválido ou expirado", err)
	}

	if !parsedToken.Valid {
		return nil, apperror.Unauthorized("Token inválido", nil)
	}

	if claims.ExpiresAt == nil {
		return nil, apperror.Unauthorized("Token sem expiração", nil)
	}

	return &JwtToken{
		UserID:             claims.UserID,
		OrganizationID:     claims.OrganizationID,
		Roles:              claims.Roles,
		TutorialCompleted:  claims.TutorialCompleted,
		CompletedTutorials: claims.CompletedTutorials,
		Value:              tokenString,
		Exp:                claims.ExpiresAt.Unix(),
		Method:             parsedToken.Method.Alg(),
	}, nil
}
