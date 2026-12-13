package service_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	dto "github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain/DTO"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/service"
)

type MockNotificationPreferenceRepository struct {
	preferences []domain.NotificationPreference
}

func (m *MockNotificationPreferenceRepository) ListByOrganization(organizationID uuid.UUID) ([]domain.NotificationPreference, error) {
	items := make([]domain.NotificationPreference, 0)
	for _, preference := range m.preferences {
		if preference.OrganizationID == organizationID {
			items = append(items, preference)
		}
	}

	return items, nil
}

func (m *MockNotificationPreferenceRepository) ListUserIDsByType(organizationID uuid.UUID, notificationType domain.NotificationType) ([]uuid.UUID, error) {
	userIDs := make([]uuid.UUID, 0)
	for _, preference := range m.preferences {
		if preference.OrganizationID == organizationID && preference.Type == notificationType {
			userIDs = append(userIDs, preference.UserID)
		}
	}

	return userIDs, nil
}

func (m *MockNotificationPreferenceRepository) ReplaceForOrganization(organizationID uuid.UUID, preferences []domain.NotificationPreference) error {
	kept := make([]domain.NotificationPreference, 0)
	for _, preference := range m.preferences {
		if preference.OrganizationID != organizationID {
			kept = append(kept, preference)
		}
	}

	m.preferences = append(kept, preferences...)

	return nil
}

func newNotificationTestService(
	preferenceRepo *MockNotificationPreferenceRepository,
	userRepo *MockUserRepository,
	orgRepo *MockOrganizationRepository,
	messageRepo *MockMessageRepository,
	sender *MockEmailSender,
) *service.NotificationService {
	return service.NewNotificationService(preferenceRepo, userRepo, orgRepo, messageRepo, sender)
}

func TestNotificationService_GetAndUpdateSettings(t *testing.T) {
	organizationID := uuid.New()
	firstUserID := uuid.New()
	secondUserID := uuid.New()

	userRepo := &MockUserRepository{
		users: []domain.User{
			{ID: firstUserID, OrganizationID: organizationID, Name: "Primeiro", Email: "primeiro@teste.com", Active: true},
			{ID: secondUserID, OrganizationID: organizationID, Name: "Segundo", Email: "segundo@teste.com", Active: true},
		},
	}
	preferenceRepo := &MockNotificationPreferenceRepository{
		preferences: []domain.NotificationPreference{
			{ID: uuid.New(), OrganizationID: organizationID, UserID: firstUserID, Type: domain.NotificationItemEntry},
		},
	}
	notificationService := newNotificationTestService(
		preferenceRepo,
		userRepo,
		&MockOrganizationRepository{},
		&MockMessageRepository{},
		&MockEmailSender{},
	)

	response, err := notificationService.GetSettings(organizationID)
	if err != nil {
		t.Fatalf("GetSettings() retornou erro: %v", err)
	}

	if len(response.Types) != 4 {
		t.Fatalf("esperava 4 tipos de notificação, obteve %d", len(response.Types))
	}

	foundItemEntry := false
	for _, settings := range response.Types {
		if settings.Type == string(domain.NotificationItemEntry) {
			foundItemEntry = true
			if len(settings.UserIDs) != 1 || settings.UserIDs[0] != firstUserID {
				t.Errorf("item_entry deveria ter o primeiro usuário, obteve %v", settings.UserIDs)
			}
			if len(settings.Users) != 1 || settings.Users[0].ID != firstUserID {
				t.Errorf("item_entry deveria retornar os dados do usuário selecionado, obteve %v", settings.Users)
			}
		}
	}

	if !foundItemEntry {
		t.Error("resposta deveria conter o tipo item_entry")
	}

	listResponse, err := notificationService.ListUsers("1", "1", "", organizationID)
	if err != nil {
		t.Fatalf("ListUsers() retornou erro: %v", err)
	}

	if len(listResponse.Items) != 1 {
		t.Fatalf("esperava 1 usuário na primeira página, obteve %d", len(listResponse.Items))
	}

	if listResponse.Pages.Total != 2 || listResponse.Pages.Pages != 2 {
		t.Errorf("paginação inesperada: %+v", listResponse.Pages)
	}

	searchResponse, err := notificationService.ListUsers("1", "10", "segundo", organizationID)
	if err != nil {
		t.Fatalf("ListUsers() com busca retornou erro: %v", err)
	}

	if len(searchResponse.Items) != 1 || searchResponse.Items[0].ID != secondUserID {
		t.Errorf("busca deveria retornar o segundo usuário, obteve %v", searchResponse.Items)
	}

	err = notificationService.UpdateSettings(organizationID, dto.UpdateNotificationSettingsRequest{
		Preferences: []dto.NotificationPreferenceInput{
			{Type: string(domain.NotificationProcessEntry), UserIDs: []uuid.UUID{firstUserID, secondUserID}},
			{Type: string(domain.NotificationItemExit), UserIDs: []uuid.UUID{secondUserID}},
		},
	})
	if err != nil {
		t.Fatalf("UpdateSettings() retornou erro: %v", err)
	}

	if len(preferenceRepo.preferences) != 3 {
		t.Fatalf("esperava 3 preferências após atualização, obteve %d", len(preferenceRepo.preferences))
	}

	if err := notificationService.UpdateSettings(organizationID, dto.UpdateNotificationSettingsRequest{
		Preferences: []dto.NotificationPreferenceInput{
			{Type: "invalido", UserIDs: []uuid.UUID{firstUserID}},
		},
	}); err == nil {
		t.Error("UpdateSettings() deveria rejeitar tipo inválido")
	}
}

func TestNotificationService_NotifyIndividualEntry(t *testing.T) {
	organizationID := uuid.New()
	entryUserID := uuid.New()
	exitUserID := uuid.New()

	userRepo := &MockUserRepository{
		users: []domain.User{
			{ID: entryUserID, OrganizationID: organizationID, Name: "Entrada", Email: "entrada@teste.com", Active: true},
			{ID: exitUserID, OrganizationID: organizationID, Name: "Saída", Email: "saida@teste.com", Active: true},
		},
	}
	preferenceRepo := &MockNotificationPreferenceRepository{
		preferences: []domain.NotificationPreference{
			{ID: uuid.New(), OrganizationID: organizationID, UserID: entryUserID, Type: domain.NotificationItemEntry},
			{ID: uuid.New(), OrganizationID: organizationID, UserID: exitUserID, Type: domain.NotificationItemExit},
		},
	}
	messageRepo := &MockMessageRepository{}
	sender := &MockEmailSender{}
	orgRepo := &MockOrganizationRepository{
		organizations: []domain.Organization{
			{ID: organizationID, Name: "Organização Teste"},
		},
	}
	notificationService := newNotificationTestService(
		preferenceRepo,
		userRepo,
		orgRepo,
		messageRepo,
		sender,
	)

	notificationService.NotifyIndividualEntry(domain.IndividualEntry{
		OrganizationID: organizationID,
		ItemName:       "Cimento",
		CategoryName:   "Materiais",
		Direction:      domain.MovementEntry,
		Quantity:       3,
		EntryDate:      time.Now(),
		UserID:         uuid.New(),
		UserName:       "Operador",
	})

	if len(sender.sent) != 1 {
		t.Fatalf("esperava 1 notificação de entrada, obteve %d", len(sender.sent))
	}

	if sender.sent[0].ToEmail != "entrada@teste.com" {
		t.Errorf("notificação deveria ir para entrada@teste.com, foi para %s", sender.sent[0].ToEmail)
	}

	if !strings.Contains(sender.sent[0].Subject, "Entrada de item") {
		t.Errorf("assunto inesperado: %s", sender.sent[0].Subject)
	}

	if len(messageRepo.messages) != 1 || messageRepo.messages[0].Status != domain.MessageStatusCompleted {
		t.Error("mensagem deveria ser persistida como completed")
	}

	for _, expected := range []string{"ENTRADA", "Cimento", "+3", "adicionado ao estoque", "Operador", "Data e hora"} {
		if !strings.Contains(sender.sent[0].HTMLContent, expected) {
			t.Errorf("HTML da entrada deveria conter %q", expected)
		}
	}

	notificationService.NotifyIndividualEntry(domain.IndividualEntry{
		OrganizationID: organizationID,
		ItemName:       "Cimento",
		Direction:      domain.MovementExit,
		Quantity:       1,
		EntryDate:      time.Now(),
		UserID:         uuid.New(),
		UserName:       "Operador",
	})

	if len(sender.sent) != 2 {
		t.Fatalf("esperava 2 notificações, obteve %d", len(sender.sent))
	}

	if sender.sent[1].ToEmail != "saida@teste.com" {
		t.Errorf("notificação de saída deveria ir para saida@teste.com, foi para %s", sender.sent[1].ToEmail)
	}

	for _, expected := range []string{"SAÍDA", "Cimento", "-1", "removido do estoque", "Operador"} {
		if !strings.Contains(sender.sent[1].HTMLContent, expected) {
			t.Errorf("HTML da saída deveria conter %q", expected)
		}
	}
}

func TestNotificationService_NotifyProcessFinalized(t *testing.T) {
	organizationID := uuid.New()
	userID := uuid.New()

	userRepo := &MockUserRepository{
		users: []domain.User{
			{ID: userID, OrganizationID: organizationID, Name: "Administrador", Email: "admin@teste.com", Active: true},
		},
	}
	preferenceRepo := &MockNotificationPreferenceRepository{
		preferences: []domain.NotificationPreference{
			{ID: uuid.New(), OrganizationID: organizationID, UserID: userID, Type: domain.NotificationProcessEntry},
			{ID: uuid.New(), OrganizationID: organizationID, UserID: userID, Type: domain.NotificationProcessExit},
		},
	}
	sender := &MockEmailSender{}
	notificationService := newNotificationTestService(
		preferenceRepo,
		userRepo,
		&MockOrganizationRepository{
			organizations: []domain.Organization{{ID: organizationID, Name: "Organização Teste"}},
		},
		&MockMessageRepository{},
		sender,
	)

	notificationService.NotifyProcessFinalized(domain.CountingProcess{
		OrganizationID: organizationID,
		Name:           "Contagem mensal",
		Direction:      domain.MovementEntry,
		Items: []domain.CountingItem{
			{ItemName: "Cimento", Direction: domain.MovementEntry, Quantity: 5},
			{ItemName: "Areia", Direction: domain.MovementExit, Quantity: 2},
		},
	}, userID)

	if len(sender.sent) != 2 {
		t.Fatalf("esperava notificação de entrada e saída, obteve %d", len(sender.sent))
	}

	if !strings.Contains(sender.sent[0].TextContent, "Itens movimentados: 1") {
		t.Errorf("texto da notificação de entrada inesperado: %s", sender.sent[0].TextContent)
	}

	if !strings.Contains(sender.sent[0].TextContent, "Quantidade total: 5") {
		t.Errorf("quantidade de entrada inesperada: %s", sender.sent[0].TextContent)
	}

	if !strings.Contains(sender.sent[1].TextContent, "Quantidade total: 2") {
		t.Errorf("quantidade de saída inesperada: %s", sender.sent[1].TextContent)
	}

	for _, expected := range []string{"Processo finalizado", "+5", "saldo total movimentado", "Itens movimentados", "Administrador", "Cimento"} {
		if !strings.Contains(sender.sent[0].HTMLContent, expected) {
			t.Errorf("HTML da finalização de entrada deveria conter %q", expected)
		}
	}

	for _, expected := range []string{"Processo finalizado", "-2", "saldo total movimentado", "Administrador", "Areia"} {
		if !strings.Contains(sender.sent[1].HTMLContent, expected) {
			t.Errorf("HTML da finalização de saída deveria conter %q", expected)
		}
	}
}
