package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/token"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/email"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

// EmailSender envia uma mensagem previamente persistida. A implementação
// concreta fica em internal/email.
type EmailSender interface {
	Send(message domain.Message) error
}

type AuthService struct {
	userRepo          repository.UserRepository
	tutorialRepo      repository.TutorialRepository
	roleRepo          repository.RoleRepository
	orgRepo           repository.OrganizationRepository
	groupRepo         repository.RoleGroupRepository
	passwordReset     repository.PasswordResetRepository
	emailVerification repository.EmailVerificationRepository
	messages          repository.MessageRepository
	emailSender       EmailSender
	frontendURL       string
	jwtSecret         []byte
}

func NewAuthService(
	userRepo repository.UserRepository,
	tutorialRepo repository.TutorialRepository,
	roleRepo repository.RoleRepository,
	orgRepo repository.OrganizationRepository,
	groupRepo repository.RoleGroupRepository,
	passwordReset repository.PasswordResetRepository,
	emailVerification repository.EmailVerificationRepository,
	messages repository.MessageRepository,
	emailSender EmailSender,
	frontendURL string,
	secret string,
) *AuthService {
	return &AuthService{
		userRepo:          userRepo,
		tutorialRepo:      tutorialRepo,
		roleRepo:          roleRepo,
		orgRepo:           orgRepo,
		groupRepo:         groupRepo,
		passwordReset:     passwordReset,
		emailVerification: emailVerification,
		messages:          messages,
		emailSender:       emailSender,
		frontendURL:       frontendURL,
		jwtSecret:         []byte(secret),
	}
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	return string(bytes), err
}

// RegisterOrganization cria a organização e o usuário dono (admin da organização).
// O usuário só consegue entrar depois de confirmar o e-mail enviado no cadastro.
func (s *AuthService) RegisterOrganization(input dto.RegisterOrganizationRequest) (*dto.RegisterOrganizationResponse, error) {
	validate := validator.New(validator.WithRequiredStructEnabled())
	if err := validate.Struct(input); err != nil {
		if validationErrs, ok := err.(validator.ValidationErrors); ok {
			fields := make([]string, 0, len(validationErrs))
			for _, validationErr := range validationErrs {
				fields = append(fields, validationErr.Field())
			}

			if len(fields) > 1 {
				return nil, apperror.BadRequest(
					fmt.Sprintf("Os campos: %v estão inválidos", strings.Join(fields, ", ")),
					err,
				)
			}

			return nil, apperror.BadRequest(
				fmt.Sprintf("O campo %v é inválido", strings.Join(fields, " e ")),
				err,
			)
		}

		return nil, apperror.BadRequest("Erro de validação desconhecido", err)
	}

	organizationName := strings.TrimSpace(input.OrganizationName)
	ownerName := strings.TrimSpace(input.OwnerName)
	email := strings.ToLower(strings.TrimSpace(input.Email))

	if organizationName == "" {
		return nil, apperror.BadRequest("O nome da empresa é obrigatório", nil)
	}

	if strings.TrimSpace(input.Password) == "" {
		return nil, apperror.BadRequest("A senha é obrigatória", nil)
	}

	if existingUser, _ := s.userRepo.FindByEmail(email); existingUser != nil {
		return nil, apperror.BadRequest("Já existe um usuário com esse email", nil)
	}

	if existingOrganization, _ := s.orgRepo.FindByEmail(email); existingOrganization != nil {
		return nil, apperror.BadRequest("Já existe uma organização com esse email", nil)
	}

	passwordHash, err := hashPassword(input.Password)
	if err != nil {
		return nil, apperror.InternalServerError("Erro ao gerar hash de senha do usuário", err)
	}

	organization := domain.Organization{
		ID:     uuid.New(),
		Name:   organizationName,
		Email:  email,
		Active: true,
	}

	if err := s.orgRepo.Create(organization); err != nil {
		return nil, err
	}

	user := domain.User{
		ID:             uuid.New(),
		Name:           ownerName,
		Email:          email,
		Password:       passwordHash,
		Active:         true,
		EmailVerified:  false,
		OrganizationID: organization.ID,
	}

	if _, err := s.userRepo.CreateUser(user); err != nil {
		return nil, err
	}

	if err := s.tutorialRepo.EnsureForUser(user.ID); err != nil {
		return nil, err
	}

	roles := uniqueIDs(s.roleRepo.FindAllRoles())
	if err := s.roleRepo.AssignRoles(user.ID, roles); err != nil {
		return nil, err
	}

	if err := s.groupRepo.EnsureDefaults(organization.ID); err != nil {
		return nil, err
	}

	// O cadastro já está criado; uma falha no envio pode ser resolvida pelo
	// endpoint de reenvio de verificação.
	if err := s.sendVerificationEmail(&user); err != nil {
		log.Printf("[CADASTRO] falha ao enviar verificação de e-mail para %s: %v", user.Email, err)
	}

	return &dto.RegisterOrganizationResponse{
		Email:   user.Email,
		Message: "Cadastro realizado. Confirme seu e-mail para ativar a conta.",
	}, nil
}

func (s *AuthService) Me(tokenString string) (*dto.UserResponse, error) {
	parsedToken, err := token.DecodeToken(tokenString, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(parsedToken.UserID)
	if err != nil {
		return nil, apperror.Unauthorized("Usuário inválido no token", err)
	}

	organizationID, err := uuid.Parse(parsedToken.OrganizationID)
	if err != nil {
		return nil, apperror.Unauthorized("Organização inválida no token", err)
	}

	user, err := s.userRepo.FindByID(userID, organizationID)
	if err != nil {
		return nil, err
	}

	tutorials, err := s.loadTutorials(user.ID)
	if err != nil {
		return nil, err
	}

	organization, err := s.orgRepo.FindByID(organizationID)
	if err != nil {
		return nil, err
	}

	completedIDs := completedTutorialIDs(tutorials)

	return &dto.UserResponse{
		ID:                user.ID.String(),
		Name:              user.Name,
		Email:             user.Email,
		OrganizationID:    organization.ID.String(),
		OrganizationName:  organization.Name,
		TutorialCompleted: len(completedIDs) == len(domain.TutorialCatalog),
		Tutorials:         tutorialResponses(tutorials),
		Roles:             s.roleRepo.FindNamesByIDs(parsedToken.Roles),
	}, nil
}

// CompleteTutorial marca um tutorial específico como concluído (ou pulado)
// para o usuário autenticado e reemite o cookie com a lista atualizada. A
// informação fica persistida na tabela tutorials e refletida no JWT.
func (s *AuthService) CompleteTutorial(tokenString, tutorialID string) (token.Token, error) {
	tutorialID = strings.TrimSpace(tutorialID)
	if !domain.IsKnownTutorial(tutorialID) {
		return nil, apperror.BadRequest("Tutorial inválido", nil)
	}

	parsedToken, err := token.DecodeToken(tokenString, s.jwtSecret)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(parsedToken.UserID)
	if err != nil {
		return nil, apperror.Unauthorized("Usuário inválido no token", err)
	}

	organizationID, err := uuid.Parse(parsedToken.OrganizationID)
	if err != nil {
		return nil, apperror.Unauthorized("Organização inválida no token", err)
	}

	user, err := s.userRepo.FindByID(userID, organizationID)
	if err != nil {
		return nil, err
	}

	if err := s.tutorialRepo.EnsureForUser(userID); err != nil {
		return nil, err
	}

	if err := s.tutorialRepo.UpdateStatus(
		userID,
		tutorialID,
		domain.TutorialStatusCompleted,
	); err != nil {
		return nil, err
	}

	tutorials, err := s.tutorialRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	completedIDs := completedTutorialIDs(tutorials)
	allCompleted := len(completedIDs) == len(domain.TutorialCatalog)

	if user.TutorialCompleted != allCompleted {
		user.TutorialCompleted = allCompleted

		if err := s.userRepo.Update(*user); err != nil {
			return nil, err
		}
	}

	createdToken := token.NewJwtToken(
		user.ID.String(),
		user.OrganizationID.String(),
		token.HS256,
		parsedToken.Exp,
		parsedToken.Roles,
		allCompleted,
		completedIDs,
	)

	if err := createdToken.GenerateToken(s.jwtSecret); err != nil {
		return nil, err
	}

	return createdToken, nil
}

func (s *AuthService) loadTutorials(userID uuid.UUID) ([]domain.Tutorial, error) {
	if err := s.tutorialRepo.EnsureForUser(userID); err != nil {
		return nil, err
	}

	return s.tutorialRepo.FindByUserID(userID)
}

func completedTutorialIDs(tutorials []domain.Tutorial) []string {
	completed := make([]string, 0, len(tutorials))

	for _, tutorial := range tutorials {
		if tutorial.Status == domain.TutorialStatusCompleted {
			completed = append(completed, tutorial.ID)
		}
	}

	return completed
}

func tutorialResponses(tutorials []domain.Tutorial) []dto.TutorialResponse {
	response := make([]dto.TutorialResponse, 0, len(tutorials))

	for _, tutorial := range tutorials {
		response = append(response, dto.TutorialResponse{
			ID:          tutorial.ID,
			Description: tutorial.Description,
			Status:      tutorial.Status,
		})
	}

	return response
}

func (s *AuthService) Login(email, password string) (token.Token, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return nil, apperror.Unauthorized("Credenciais inválidas", nil)
	}

	if !user.Active {
		return nil, apperror.Unauthorized("Usuário inativo", nil)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, apperror.Unauthorized("Credenciais inválidas", nil)
	}

	if !user.EmailVerified {
		return nil, apperror.Unauthorized(
			"E-mail ainda não verificado. Confirme o link enviado no cadastro.",
			nil,
		)
	}

	roles := s.roleRepo.FindAllRolesFromUser(user.ID)
	roles = uniqueIDs(append(roles, s.roleRepo.FindAllRolesFromGroups(user.ID, user.OrganizationID)...))

	tutorials, err := s.loadTutorials(user.ID)
	if err != nil {
		return nil, err
	}

	completedIDs := completedTutorialIDs(tutorials)

	createdToken := token.NewJwtToken(
		user.ID.String(),
		user.OrganizationID.String(),
		token.HS256,
		token.ExpireIn8,
		roles,
		len(completedIDs) == len(domain.TutorialCatalog),
		completedIDs,
	)

	if err := createdToken.GenerateToken(s.jwtSecret); err != nil {
		return nil, err
	}

	return createdToken, nil
}

// ForgotPassword cria um token de uso único e envia o link por e-mail. A
// resposta é sempre a mesma, exista ou não a conta, para não revelar quais
// e-mails estão cadastrados.
func (s *AuthService) ForgotPassword(emailAddress string) error {
	emailAddress = strings.ToLower(strings.TrimSpace(emailAddress))
	if emailAddress == "" {
		return apperror.BadRequest("O email é obrigatório", nil)
	}

	user, err := s.userRepo.FindByEmail(emailAddress)
	if err != nil {
		var appErr *apperror.AppError
		if !errors.As(err, &appErr) || appErr.StatusCode != http.StatusUnauthorized {
			log.Printf("[RECUPERAÇÃO DE SENHA] falha ao localizar usuário %s: %v", emailAddress, err)
		}

		return nil
	}

	if user == nil || !user.Active {
		return nil
	}

	if err := s.passwordReset.DeleteByUserID(user.ID); err != nil {
		return apperror.InternalServerError("Erro ao preparar recuperação de senha", err)
	}

	rawToken, err := generateSecureToken()
	if err != nil {
		return err
	}

	resetToken := domain.PasswordResetToken{
		ID:             uuid.New(),
		UserID:         user.ID,
		OrganizationID: user.OrganizationID,
		TokenHash:      hashSecureToken(rawToken),
		ExpiresAt:      time.Now().Add(domain.PasswordResetTokenTTL),
	}

	if err := s.passwordReset.Create(resetToken); err != nil {
		return err
	}

	message := email.NewPasswordResetMessage(
		user.Email,
		user.Name,
		s.passwordResetURL(rawToken),
	)
	userID := user.ID
	organizationID := user.OrganizationID
	message.UserID = &userID
	message.OrganizationID = &organizationID

	return s.createAndSendMessage(message)
}

func (s *AuthService) ResetPassword(rawToken, newPassword string) error {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return apperror.BadRequest("Token de recuperação inválido", nil)
	}

	if len(newPassword) < 8 {
		return apperror.BadRequest("A senha deve ter no mínimo 8 caracteres", nil)
	}

	resetToken, err := s.passwordReset.FindValidByHash(hashSecureToken(rawToken))
	if err != nil {
		return err
	}

	user, err := s.userRepo.FindByID(resetToken.UserID, resetToken.OrganizationID)
	if err != nil {
		return apperror.BadRequest("Token inválido ou expirado", err)
	}

	passwordHash, err := hashPassword(newPassword)
	if err != nil {
		return apperror.InternalServerError("Erro ao gerar hash de senha do usuário", err)
	}

	// Consome o token antes de alterar a senha para impedir reutilização
	// concorrente do mesmo link.
	if err := s.passwordReset.MarkUsed(resetToken.ID); err != nil {
		return err
	}

	user.Password = passwordHash

	return s.userRepo.Update(*user)
}

func (s *AuthService) passwordResetURL(rawToken string) string {
	baseURL := strings.TrimRight(strings.TrimSpace(s.frontendURL), "/")
	if baseURL == "" {
		baseURL = "http://localhost:4200"
	}

	return fmt.Sprintf("%s/recuperar-senha?token=%s", baseURL, url.QueryEscape(rawToken))
}

// VerifyEmail confirma o e-mail do usuário a partir do token enviado no
// cadastro. O token é de uso único e vale por 24 horas.
func (s *AuthService) VerifyEmail(rawToken string) error {
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return apperror.BadRequest("Token de verificação inválido", nil)
	}

	verificationToken, err := s.emailVerification.FindValidByHash(hashSecureToken(rawToken))
	if err != nil {
		return err
	}

	user, err := s.userRepo.FindByID(verificationToken.UserID, verificationToken.OrganizationID)
	if err != nil {
		return apperror.BadRequest("Token de verificação inválido ou expirado", err)
	}

	if err := s.emailVerification.MarkUsed(verificationToken.ID); err != nil {
		return err
	}

	if user.EmailVerified {
		return nil
	}

	user.EmailVerified = true

	return s.userRepo.Update(*user)
}

// ResendVerificationEmail reenvia o link de confirmação. A resposta é sempre
// silenciosa para não revelar se o e-mail está cadastrado.
func (s *AuthService) ResendVerificationEmail(emailAddress string) error {
	emailAddress = strings.ToLower(strings.TrimSpace(emailAddress))
	if emailAddress == "" {
		return nil
	}

	user, err := s.userRepo.FindByEmail(emailAddress)
	if err != nil || user == nil || !user.Active || user.EmailVerified {
		return nil
	}

	if err := s.sendVerificationEmail(user); err != nil {
		log.Printf("[VERIFICAÇÃO DE E-MAIL] falha ao reenviar para %s: %v", user.Email, err)
	}

	return nil
}

func (s *AuthService) sendVerificationEmail(user *domain.User) error {
	if err := s.emailVerification.DeleteByUserID(user.ID); err != nil {
		return err
	}

	rawToken, err := generateSecureToken()
	if err != nil {
		return err
	}

	verificationToken := domain.EmailVerificationToken{
		ID:             uuid.New(),
		UserID:         user.ID,
		OrganizationID: user.OrganizationID,
		TokenHash:      hashSecureToken(rawToken),
		ExpiresAt:      time.Now().Add(domain.EmailVerificationTokenTTL),
	}

	if err := s.emailVerification.Create(verificationToken); err != nil {
		return err
	}

	message := email.NewEmailVerificationMessage(
		user.Email,
		user.Name,
		s.emailVerificationURL(rawToken),
	)
	userID := user.ID
	organizationID := user.OrganizationID
	message.UserID = &userID
	message.OrganizationID = &organizationID

	return s.createAndSendMessage(message)
}

func (s *AuthService) emailVerificationURL(rawToken string) string {
	baseURL := strings.TrimRight(strings.TrimSpace(s.frontendURL), "/")
	if baseURL == "" {
		baseURL = "http://localhost:4200"
	}

	return fmt.Sprintf("%s/verificar-email?token=%s", baseURL, url.QueryEscape(rawToken))
}

// createAndSendMessage persiste o e-mail como pending, envia e atualiza o
// resultado para completed ou error. Falhas de envio ficam registradas na
// própria mensagem e não são devolvidas ao chamador.
func (s *AuthService) createAndSendMessage(message domain.Message) error {
	return deliverMessage(s.messages, s.emailSender, message)
}

func generateSecureToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", apperror.InternalServerError("Erro ao gerar token de segurança", err)
	}

	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func hashSecureToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))

	return hex.EncodeToString(sum[:])
}
