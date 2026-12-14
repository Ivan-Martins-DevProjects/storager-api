package service_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	apperror "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/app_error"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/service"
)

type MockUserRepository struct {
	users []domain.User
}

func (m *MockUserRepository) FindByEmail(email string) (*domain.User, error) {
	for i := range m.users {
		if strings.EqualFold(m.users[i].Email, email) {
			return &m.users[i], nil
		}
	}

	return nil, errors.New("not found")
}

func (m *MockUserRepository) FindByID(id uuid.UUID, organizationID uuid.UUID) (*domain.User, error) {
	for i := range m.users {
		if m.users[i].ID == id && m.users[i].OrganizationID == organizationID {
			return &m.users[i], nil
		}
	}

	return nil, errors.New("not found")
}

func (m *MockUserRepository) ListAllActive(organizationID uuid.UUID) ([]domain.User, error) {
	users := make([]domain.User, 0, len(m.users))
	for _, user := range m.users {
		if user.OrganizationID == organizationID && user.Active {
			users = append(users, user)
		}
	}

	return users, nil
}

func (m *MockUserRepository) ListActive(pg *repository.Pagination, search string, organizationID uuid.UUID) ([]domain.User, *repository.Pagination, error) {
	users := make([]domain.User, 0)
	term := strings.ToLower(strings.TrimSpace(search))

	for _, user := range m.users {
		if user.OrganizationID != organizationID || !user.Active {
			continue
		}

		if term != "" &&
			!strings.Contains(strings.ToLower(user.Name), term) &&
			!strings.Contains(strings.ToLower(user.Email), term) {
			continue
		}

		users = append(users, user)
	}

	start := pg.Offset
	if start > len(users) {
		start = len(users)
	}

	end := start + pg.PageSize
	if end > len(users) {
		end = len(users)
	}

	return users[start:end], pg, nil
}

func (m *MockUserRepository) CountActive(search string, organizationID uuid.UUID) (int64, error) {
	users, _, err := m.ListActive(&repository.Pagination{Page: 1, PageSize: 1000}, search, organizationID)
	if err != nil {
		return 0, err
	}

	return int64(len(users)), nil
}

func (m *MockUserRepository) List(pg *repository.Pagination, search string, organizationID uuid.UUID) ([]domain.User, *repository.Pagination, error) {
	return m.users, pg, nil
}

func (m *MockUserRepository) Count(search string, organizationID uuid.UUID) (int64, error) {
	return int64(len(m.users)), nil
}

func (m *MockUserRepository) CreateUser(user domain.User) (string, error) {
	for _, existing := range m.users {
		if strings.EqualFold(existing.Email, user.Email) {
			return "", errors.New("email já cadastrado")
		}
	}

	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}

	m.users = append(m.users, user)

	return user.ID.String(), nil
}

func (m *MockUserRepository) Update(user domain.User) error {
	for i := range m.users {
		if m.users[i].ID == user.ID && m.users[i].OrganizationID == user.OrganizationID {
			m.users[i] = user
			return nil
		}
	}

	return errors.New("not found")
}

func (m *MockUserRepository) Delete(id uuid.UUID, organizationID uuid.UUID) error {
	return nil
}

type MockTutorialRepository struct {
	tutorials []domain.Tutorial
}

func (m *MockTutorialRepository) EnsureForUser(userID uuid.UUID) error {
	for _, definition := range domain.TutorialCatalog {
		found := false

		for _, tutorial := range m.tutorials {
			if tutorial.UserID == userID && tutorial.ID == definition.ID {
				found = true
				break
			}
		}

		if !found {
			m.tutorials = append(m.tutorials, domain.Tutorial{
				ID:          definition.ID,
				UserID:      userID,
				Description: definition.Description,
				Status:      domain.TutorialStatusPending,
			})
		}
	}

	return nil
}

func (m *MockTutorialRepository) FindByUserID(userID uuid.UUID) ([]domain.Tutorial, error) {
	tutorials := make([]domain.Tutorial, 0)

	for _, tutorial := range m.tutorials {
		if tutorial.UserID == userID {
			tutorials = append(tutorials, tutorial)
		}
	}

	return tutorials, nil
}

func (m *MockTutorialRepository) UpdateStatus(userID uuid.UUID, tutorialID string, status string) error {
	for i := range m.tutorials {
		if m.tutorials[i].UserID == userID && m.tutorials[i].ID == tutorialID {
			m.tutorials[i].Status = status
			return nil
		}
	}

	return errors.New("tutorial não encontrado")
}

func (m *MockTutorialRepository) ResetForUser(userID uuid.UUID) error {
	for i := range m.tutorials {
		if m.tutorials[i].UserID == userID {
			m.tutorials[i].Status = domain.TutorialStatusPending
		}
	}

	return nil
}

type MockRoleRepository struct{}

func (m *MockRoleRepository) FindByName(roleName string) (uuid.UUID, error) {
	return uuid.New(), nil
}

func (m *MockRoleRepository) FindAllRoles() []uuid.UUID {
	return []uuid.UUID{uuid.New()}
}

func (m *MockRoleRepository) FindAllRolesFromUser(userId uuid.UUID) []uuid.UUID {
	return []uuid.UUID{uuid.New()}
}

func (m *MockRoleRepository) FindAllRolesFromGroups(userId uuid.UUID, organizationID uuid.UUID) []uuid.UUID {
	return nil
}

func (m *MockRoleRepository) FindAllRolesWithDetails() ([]domain.Roles, error) {
	return nil, nil
}

func (m *MockRoleRepository) FindRolesByIDs(ids []uuid.UUID) ([]domain.Roles, error) {
	return nil, nil
}

func (m *MockRoleRepository) FindNamesByIDs(ids []uuid.UUID) []string {
	return []string{"admin"}
}

func (m *MockRoleRepository) AssignRoles(userID uuid.UUID, roleIDs []uuid.UUID) error {
	return nil
}

func (m *MockRoleRepository) DeleteUserRoles(userID uuid.UUID) error {
	return nil
}

type MockOrganizationRepository struct {
	organizations []domain.Organization
}

func (m *MockOrganizationRepository) Create(organization domain.Organization) error {
	for _, existing := range m.organizations {
		if strings.EqualFold(existing.Email, organization.Email) {
			return errors.New("organização já cadastrada")
		}
	}

	m.organizations = append(m.organizations, organization)

	return nil
}

func (m *MockOrganizationRepository) FindByID(id uuid.UUID) (*domain.Organization, error) {
	for _, organization := range m.organizations {
		if organization.ID == id {
			return &organization, nil
		}
	}

	return nil, errors.New("not found")
}

func (m *MockOrganizationRepository) FindByEmail(email string) (*domain.Organization, error) {
	return nil, errors.New("not found")
}

func (m *MockOrganizationRepository) ListAll() ([]domain.Organization, error) {
	return m.organizations, nil
}

func (m *MockOrganizationRepository) Update(organization domain.Organization) error {
	return nil
}

func (m *MockOrganizationRepository) Delete(id uuid.UUID) error {
	return nil
}

func (m *MockOrganizationRepository) Count() (int64, error) {
	return int64(len(m.organizations)), nil
}

type MockRoleGroupRepository struct{}

func (m *MockRoleGroupRepository) ListAll(organizationID uuid.UUID) ([]domain.RoleGroup, error) {
	return nil, nil
}

func (m *MockRoleGroupRepository) FindByID(id uuid.UUID, organizationID uuid.UUID) (*domain.RoleGroup, error) {
	return nil, nil
}

func (m *MockRoleGroupRepository) Create(group domain.RoleGroup) error {
	return nil
}

func (m *MockRoleGroupRepository) Update(group domain.RoleGroup) error {
	return nil
}

func (m *MockRoleGroupRepository) Delete(id uuid.UUID, organizationID uuid.UUID) error {
	return nil
}

func (m *MockRoleGroupRepository) FindRoleIDs(groupID uuid.UUID, organizationID uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func (m *MockRoleGroupRepository) ReplaceRoles(groupID uuid.UUID, roleIDs []uuid.UUID, organizationID uuid.UUID) error {
	return nil
}

func (m *MockRoleGroupRepository) FindGroupsForUser(userID uuid.UUID, organizationID uuid.UUID) ([]domain.RoleGroup, error) {
	return nil, nil
}

func (m *MockRoleGroupRepository) ReplaceGroupsForUser(userID uuid.UUID, groupIDs []uuid.UUID, organizationID uuid.UUID) error {
	return nil
}

func (m *MockRoleGroupRepository) EnsureDefaults(organizationID uuid.UUID) error {
	return nil
}

type MockPasswordResetRepository struct {
	tokens []domain.PasswordResetToken
}

func (m *MockPasswordResetRepository) Create(token domain.PasswordResetToken) error {
	if token.ID == uuid.Nil {
		token.ID = uuid.New()
	}

	m.tokens = append(m.tokens, token)

	return nil
}

func (m *MockPasswordResetRepository) FindValidByHash(hash string) (*domain.PasswordResetToken, error) {
	for i := range m.tokens {
		token := &m.tokens[i]
		if token.TokenHash == hash && token.UsedAt == nil && token.ExpiresAt.After(time.Now()) {
			return token, nil
		}
	}

	return nil, apperror.BadRequest("Token inválido ou expirado", nil)
}

func (m *MockPasswordResetRepository) MarkUsed(id uuid.UUID) error {
	for i := range m.tokens {
		if m.tokens[i].ID == id {
			usedAt := time.Now()
			m.tokens[i].UsedAt = &usedAt
			return nil
		}
	}

	return apperror.BadRequest("Token inválido ou expirado", nil)
}

func (m *MockPasswordResetRepository) DeleteByUserID(userID uuid.UUID) error {
	pending := m.tokens[:0]
	for _, token := range m.tokens {
		if token.UserID != userID {
			pending = append(pending, token)
		}
	}

	m.tokens = pending

	return nil
}

type MockEmailVerificationRepository struct {
	tokens []domain.EmailVerificationToken
}

func (m *MockEmailVerificationRepository) Create(token domain.EmailVerificationToken) error {
	if token.ID == uuid.Nil {
		token.ID = uuid.New()
	}

	m.tokens = append(m.tokens, token)

	return nil
}

func (m *MockEmailVerificationRepository) FindValidByHash(hash string) (*domain.EmailVerificationToken, error) {
	for i := range m.tokens {
		token := &m.tokens[i]
		if token.TokenHash == hash && token.UsedAt == nil && token.ExpiresAt.After(time.Now()) {
			return token, nil
		}
	}

	return nil, apperror.BadRequest("Token de verificação inválido ou expirado", nil)
}

func (m *MockEmailVerificationRepository) MarkUsed(id uuid.UUID) error {
	for i := range m.tokens {
		if m.tokens[i].ID == id {
			usedAt := time.Now()
			m.tokens[i].UsedAt = &usedAt
			return nil
		}
	}

	return apperror.BadRequest("Token de verificação inválido ou expirado", nil)
}

func (m *MockEmailVerificationRepository) DeleteByUserID(userID uuid.UUID) error {
	pending := m.tokens[:0]
	for _, token := range m.tokens {
		if token.UserID != userID {
			pending = append(pending, token)
		}
	}

	m.tokens = pending

	return nil
}

type MockEmailSender struct {
	sent []domain.Message
	err  error
}

func (m *MockEmailSender) Send(message domain.Message) error {
	if m.err != nil {
		return m.err
	}

	m.sent = append(m.sent, message)

	return nil
}

type MockMessageRepository struct {
	messages []domain.Message
}

func (m *MockMessageRepository) Create(message domain.Message) error {
	if message.ID == uuid.Nil {
		message.ID = uuid.New()
	}

	if message.Status == "" {
		message.Status = domain.MessageStatusPending
	}

	m.messages = append(m.messages, message)

	return nil
}

func (m *MockMessageRepository) MarkCompleted(id uuid.UUID, sentAt time.Time) error {
	for i := range m.messages {
		if m.messages[i].ID == id {
			m.messages[i].Status = domain.MessageStatusCompleted
			m.messages[i].ErrorMessage = ""
			m.messages[i].SentAt = &sentAt
			return nil
		}
	}

	return errors.New("message not found")
}

func (m *MockMessageRepository) MarkError(id uuid.UUID, errorMessage string) error {
	for i := range m.messages {
		if m.messages[i].ID == id {
			m.messages[i].Status = domain.MessageStatusError
			m.messages[i].ErrorMessage = errorMessage
			return nil
		}
	}

	return errors.New("message not found")
}

func TestAuthService_RegisterOrganization(t *testing.T) {
	userRepo := &MockUserRepository{}
	tutorialRepo := &MockTutorialRepository{}
	orgRepo := &MockOrganizationRepository{}
	messageRepo := &MockMessageRepository{}
	sender := &MockEmailSender{}
	authService := service.NewAuthService(
		userRepo,
		tutorialRepo,
		&MockRoleRepository{},
		orgRepo,
		&MockRoleGroupRepository{},
		&MockPasswordResetRepository{},
		&MockEmailVerificationRepository{},
		messageRepo,
		sender,
		"http://localhost:4200",
		"test-secret",
	)

	input := dto.RegisterOrganizationRequest{
		OrganizationName: "Empresa Teste",
		OwnerName:        "Usuário Dono",
		Email:            "dono@teste.com",
		Password:         "senha12345",
	}

	response, err := authService.RegisterOrganization(input)
	if err != nil {
		t.Fatalf("RegisterOrganization() retornou erro: %v", err)
	}

	if response == nil || response.Email != input.Email {
		t.Fatalf("RegisterOrganization() deveria retornar o e-mail cadastrado, obteve %+v", response)
	}

	if len(userRepo.users) != 1 {
		t.Fatalf("esperava 1 usuário criado, obteve %d", len(userRepo.users))
	}

	if len(orgRepo.organizations) != 1 {
		t.Fatalf("esperava 1 organização criada, obteve %d", len(orgRepo.organizations))
	}

	if userRepo.users[0].OrganizationID != orgRepo.organizations[0].ID {
		t.Error("usuário deveria estar vinculado à organização criada")
	}

	if userRepo.users[0].EmailVerified {
		t.Error("usuário recém-cadastrado deveria estar com e-mail não verificado")
	}

	if len(sender.sent) != 1 {
		t.Fatalf("esperava 1 e-mail de verificação, obteve %d", len(sender.sent))
	}

	if len(messageRepo.messages) != 1 || messageRepo.messages[0].Status != domain.MessageStatusCompleted {
		t.Error("e-mail de verificação deveria ser registrado como completed em messages")
	}

	if _, err := authService.Login(input.Email, input.Password); err == nil {
		t.Error("Login() deveria falhar antes da verificação do e-mail")
	}

	verificationToken := resetTokenFromMessage(t, sender.sent[0])
	if err := authService.VerifyEmail(verificationToken); err != nil {
		t.Fatalf("VerifyEmail() retornou erro: %v", err)
	}

	if !userRepo.users[0].EmailVerified {
		t.Error("usuário deveria estar com e-mail verificado após VerifyEmail()")
	}

	if err := authService.VerifyEmail(verificationToken); err == nil {
		t.Error("o mesmo token de verificação não deveria ser reutilizado")
	}

	loginToken, err := authService.Login(input.Email, input.Password)
	if err != nil {
		t.Fatalf("Login() após verificação retornou erro: %v", err)
	}

	if loginToken.GetOrganizationID() != orgRepo.organizations[0].ID.String() {
		t.Error("token de login deveria conter a organização do usuário")
	}

	if len(tutorialRepo.tutorials) != len(domain.TutorialCatalog) {
		t.Fatalf(
			"esperava %d tutoriais criados, obteve %d",
			len(domain.TutorialCatalog),
			len(tutorialRepo.tutorials),
		)
	}

	updatedToken, err := authService.CompleteTutorial(
		loginToken.GetValue(),
		domain.TutorialDashboard,
	)
	if err != nil {
		t.Fatalf("CompleteTutorial() retornou erro: %v", err)
	}

	if updatedToken == nil {
		t.Fatal("CompleteTutorial() deveria devolver o token atualizado")
	}

	for _, tutorial := range tutorialRepo.tutorials {
		if tutorial.ID == domain.TutorialDashboard &&
			tutorial.Status != domain.TutorialStatusCompleted {
			t.Error("o tutorial do dashboard deveria estar concluído")
		}

		if tutorial.ID != domain.TutorialDashboard &&
			tutorial.Status != domain.TutorialStatusPending {
			t.Error("apenas o tutorial do dashboard deveria ter sido concluído")
		}
	}

	if _, err := authService.CompleteTutorial(
		loginToken.GetValue(),
		"tutorial-inexistente",
	); err == nil {
		t.Error("CompleteTutorial() deveria rejeitar um tutorial desconhecido")
	}

	if _, err := authService.Login("  "+strings.ToUpper(input.Email)+" ", input.Password); err != nil {
		t.Errorf("Login() deveria normalizar maiúsculas e espaços do e-mail: %v", err)
	}

	if _, err := authService.Login(input.Email, "senha-incorreta"); err == nil {
		t.Error("Login() com senha incorreta deveria falhar")
	}
}

func TestAuthService_ResendVerificationEmail(t *testing.T) {
	userRepo := &MockUserRepository{
		users: []domain.User{
			{
				ID:             uuid.New(),
				OrganizationID: uuid.New(),
				Name:           "Usuário Dono",
				Email:          "dono@teste.com",
				Password:       "hash",
				Active:         true,
				EmailVerified:  false,
			},
		},
	}
	verificationRepo := &MockEmailVerificationRepository{}
	messageRepo := &MockMessageRepository{}
	sender := &MockEmailSender{}
	authService := service.NewAuthService(
		userRepo,
		&MockTutorialRepository{},
		&MockRoleRepository{},
		&MockOrganizationRepository{},
		&MockRoleGroupRepository{},
		&MockPasswordResetRepository{},
		verificationRepo,
		messageRepo,
		sender,
		"http://localhost:4200",
		"test-secret",
	)

	if err := authService.ResendVerificationEmail("dono@teste.com"); err != nil {
		t.Fatalf("ResendVerificationEmail() retornou erro: %v", err)
	}

	if len(sender.sent) != 1 {
		t.Fatalf("esperava 1 e-mail de verificação, obteve %d", len(sender.sent))
	}

	if len(verificationRepo.tokens) != 1 {
		t.Fatalf("esperava 1 token de verificação, obteve %d", len(verificationRepo.tokens))
	}

	if err := authService.ResendVerificationEmail("dono@teste.com"); err != nil {
		t.Fatalf("segundo ResendVerificationEmail() retornou erro: %v", err)
	}

	if len(verificationRepo.tokens) != 1 {
		t.Error("reenvio deveria invalidar o token anterior e manter apenas o novo")
	}

	userRepo.users[0].EmailVerified = true
	if err := authService.ResendVerificationEmail("dono@teste.com"); err != nil {
		t.Fatalf("ResendVerificationEmail() para conta verificada retornou erro: %v", err)
	}

	if len(sender.sent) != 2 {
		t.Error("não deveria reenviar verificação para conta já verificada")
	}
}

func TestAuthService_RegisterOrganizationValidation(t *testing.T) {
	authService := service.NewAuthService(
		&MockUserRepository{},
		&MockTutorialRepository{},
		&MockRoleRepository{},
		&MockOrganizationRepository{},
		&MockRoleGroupRepository{},
		&MockPasswordResetRepository{},
		&MockEmailVerificationRepository{},
		&MockMessageRepository{},
		&MockEmailSender{},
		"http://localhost:4200",
		"test-secret",
	)

	tests := []dto.RegisterOrganizationRequest{
		{OrganizationName: "", OwnerName: "Dono", Email: "a@b.com", Password: "senha12345"},
		{OrganizationName: "Empresa", OwnerName: "", Email: "a@b.com", Password: "senha12345"},
		{OrganizationName: "Empresa", OwnerName: "Dono", Email: "invalido", Password: "senha12345"},
		{OrganizationName: "Empresa", OwnerName: "Dono", Email: "a@b.com", Password: "123"},
	}

	for _, input := range tests {
		if _, err := authService.RegisterOrganization(input); err == nil {
			t.Errorf("RegisterOrganization(%+v) deveria falhar na validação", input)
		}
	}
}

func newRecoveryAuthService(
	userRepo *MockUserRepository,
	resetRepo *MockPasswordResetRepository,
	messageRepo *MockMessageRepository,
	sender *MockEmailSender,
) *service.AuthService {
	return service.NewAuthService(
		userRepo,
		&MockTutorialRepository{},
		&MockRoleRepository{},
		&MockOrganizationRepository{},
		&MockRoleGroupRepository{},
		resetRepo,
		&MockEmailVerificationRepository{},
		messageRepo,
		sender,
		"https://app.storager.test",
		"test-secret",
	)
}

func resetTokenFromMessage(t *testing.T, message domain.Message) string {
	t.Helper()

	const marker = "token="

	index := strings.Index(message.TextContent, marker)
	if index == -1 {
		t.Fatal("mensagem deveria conter o link de recuperação")
	}

	token := strings.TrimSpace(message.TextContent[index+len(marker):])
	if newline := strings.IndexAny(token, "\r\n"); newline != -1 {
		token = token[:newline]
	}

	token = strings.TrimSpace(token)
	if token == "" {
		t.Fatal("link de recuperação deveria conter o token")
	}

	return token
}

func TestAuthService_ForgotPasswordSendsEmail(t *testing.T) {
	organizationID := uuid.New()
	userRepo := &MockUserRepository{
		users: []domain.User{
			{
				ID:             uuid.New(),
				OrganizationID: organizationID,
				Name:           "Usuário Dono",
				Email:          "dono@teste.com",
				Password:       "hash-antigo",
				Active:         true,
			},
		},
	}
	resetRepo := &MockPasswordResetRepository{}
	messageRepo := &MockMessageRepository{}
	sender := &MockEmailSender{}
	authService := newRecoveryAuthService(userRepo, resetRepo, messageRepo, sender)

	if err := authService.ForgotPassword("  DONO@TESTE.COM "); err != nil {
		t.Fatalf("ForgotPassword() retornou erro: %v", err)
	}

	if len(resetRepo.tokens) != 1 {
		t.Fatalf("esperava 1 token de recuperação, obteve %d", len(resetRepo.tokens))
	}

	if len(sender.sent) != 1 {
		t.Fatalf("esperava 1 e-mail enviado, obteve %d", len(sender.sent))
	}

	if sender.sent[0].Status != domain.MessageStatusPending {
		t.Errorf("e-mail deveria ser enviado com status pending, obteve %s", sender.sent[0].Status)
	}

	if sender.sent[0].ToEmail != "dono@teste.com" {
		t.Errorf("e-mail enviado para %s, esperava dono@teste.com", sender.sent[0].ToEmail)
	}

	if !strings.Contains(sender.sent[0].TextContent, "https://app.storager.test/recuperar-senha?token=") {
		t.Errorf("URL de recuperação inesperada: %s", sender.sent[0].TextContent)
	}

	rawToken := resetTokenFromMessage(t, sender.sent[0])
	if resetRepo.tokens[0].TokenHash == rawToken {
		t.Error("o token não deve ser armazenado em texto puro")
	}

	if resetRepo.tokens[0].OrganizationID != organizationID {
		t.Error("token deveria guardar a organização do usuário")
	}

	if remaining := time.Until(resetRepo.tokens[0].ExpiresAt); remaining > 15*time.Minute || remaining < 14*time.Minute {
		t.Errorf("token deveria expirar em cerca de 15 minutos, obteve %s", remaining)
	}

	if len(messageRepo.messages) != 1 {
		t.Fatalf("esperava 1 mensagem persistida, obteve %d", len(messageRepo.messages))
	}

	message := messageRepo.messages[0]
	if message.Status != domain.MessageStatusCompleted {
		t.Errorf("mensagem deveria estar completed, obteve %s", message.Status)
	}

	if message.SentAt == nil {
		t.Error("mensagem concluída deveria registrar sent_at")
	}

	if message.ErrorMessage != "" {
		t.Errorf("mensagem concluída não deveria ter erro, obteve %q", message.ErrorMessage)
	}
}

func TestAuthService_ForgotPasswordUnknownEmailIsSilent(t *testing.T) {
	userRepo := &MockUserRepository{}
	resetRepo := &MockPasswordResetRepository{}
	messageRepo := &MockMessageRepository{}
	sender := &MockEmailSender{}
	authService := newRecoveryAuthService(userRepo, resetRepo, messageRepo, sender)

	if err := authService.ForgotPassword("naoexiste@teste.com"); err != nil {
		t.Fatalf("ForgotPassword() deveria ser silencioso, retornou: %v", err)
	}

	if len(resetRepo.tokens) != 0 {
		t.Error("não deveria criar token para e-mail inexistente")
	}

	if len(messageRepo.messages) != 0 {
		t.Error("não deveria registrar mensagem para conta inexistente")
	}

	if len(sender.sent) != 0 {
		t.Error("não deveria enviar e-mail para conta inexistente")
	}
}

func TestAuthService_ForgotPasswordStoresBrevoError(t *testing.T) {
	userRepo := &MockUserRepository{
		users: []domain.User{
			{
				ID:             uuid.New(),
				OrganizationID: uuid.New(),
				Name:           "Usuário Dono",
				Email:          "dono@teste.com",
				Password:       "hash-antigo",
				Active:         true,
			},
		},
	}
	resetRepo := &MockPasswordResetRepository{}
	messageRepo := &MockMessageRepository{}
	sender := &MockEmailSender{
		err: errors.New("Brevo respondeu com status 400: sender not valid"),
	}
	authService := newRecoveryAuthService(userRepo, resetRepo, messageRepo, sender)

	if err := authService.ForgotPassword("dono@teste.com"); err != nil {
		t.Fatalf("ForgotPassword() não deveria expor a falha no envio: %v", err)
	}

	if len(messageRepo.messages) != 1 {
		t.Fatalf("esperava 1 mensagem persistida, obteve %d", len(messageRepo.messages))
	}

	message := messageRepo.messages[0]
	if message.Status != domain.MessageStatusError {
		t.Errorf("mensagem deveria estar error, obteve %s", message.Status)
	}

	if !strings.Contains(message.ErrorMessage, "Brevo respondeu com status 400") {
		t.Errorf("error_message deveria conter o retorno da API, obteve %q", message.ErrorMessage)
	}

	if message.SentAt != nil {
		t.Error("mensagem com erro não deveria registrar sent_at")
	}
}

func TestAuthService_ResetPassword(t *testing.T) {
	userRepo := &MockUserRepository{
		users: []domain.User{
			{
				ID:             uuid.New(),
				OrganizationID: uuid.New(),
				Name:           "Usuário Dono",
				Email:          "dono@teste.com",
				Password:       "hash-antigo",
				Active:         true,
				EmailVerified:  true,
			},
		},
	}
	resetRepo := &MockPasswordResetRepository{}
	messageRepo := &MockMessageRepository{}
	sender := &MockEmailSender{}
	authService := newRecoveryAuthService(userRepo, resetRepo, messageRepo, sender)

	if err := authService.ForgotPassword("dono@teste.com"); err != nil {
		t.Fatalf("ForgotPassword() retornou erro: %v", err)
	}

	rawToken := resetTokenFromMessage(t, sender.sent[0])

	if err := authService.ResetPassword(rawToken, "novaSenha123"); err != nil {
		t.Fatalf("ResetPassword() retornou erro: %v", err)
	}

	if _, err := authService.Login("dono@teste.com", "novaSenha123"); err != nil {
		t.Fatalf("Login() com a nova senha deveria funcionar: %v", err)
	}

	if _, err := authService.Login("dono@teste.com", "hash-antigo"); err == nil {
		t.Error("Login() com a senha antiga deveria falhar")
	}

	if err := authService.ResetPassword(rawToken, "outraSenha123"); err == nil {
		t.Error("o mesmo token não deveria ser reutilizado")
	}
}
