package repository_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/repository"
)

func newMessageTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("falha ao abrir banco de teste: %v", err)
	}

	if err := db.AutoMigrate(&domain.Message{}); err != nil {
		t.Fatalf("falha ao migrar tabela messages: %v", err)
	}

	return db
}

func TestMessageRepositoryLifecycle(t *testing.T) {
	db := newMessageTestDB(t)
	repo := repository.NewMessageRepository(db)

	pending := domain.Message{
		ID:          uuid.New(),
		ToEmail:     "dono@teste.com",
		ToName:      "Usuário Dono",
		Subject:     "Recuperação de senha — Storager",
		HTMLContent: "<p>Olá</p>",
		TextContent: "Olá",
		Status:      domain.MessageStatusPending,
	}

	if err := repo.Create(pending); err != nil {
		t.Fatalf("Create() retornou erro: %v", err)
	}

	var stored domain.Message
	if err := db.First(&stored, "id = ?", pending.ID).Error; err != nil {
		t.Fatalf("mensagem não foi persistida: %v", err)
	}

	if stored.Status != domain.MessageStatusPending {
		t.Errorf("status inicial deveria ser pending, obteve %s", stored.Status)
	}

	sentAt := time.Now()
	if err := repo.MarkCompleted(pending.ID, sentAt); err != nil {
		t.Fatalf("MarkCompleted() retornou erro: %v", err)
	}

	if err := db.First(&stored, "id = ?", pending.ID).Error; err != nil {
		t.Fatalf("mensagem não foi encontrada após conclusão: %v", err)
	}

	if stored.Status != domain.MessageStatusCompleted {
		t.Errorf("status deveria ser completed, obteve %s", stored.Status)
	}

	if stored.ErrorMessage != "" {
		t.Errorf("mensagem concluída não deveria ter erro, obteve %q", stored.ErrorMessage)
	}

	if stored.SentAt == nil {
		t.Error("mensagem concluída deveria registrar sent_at")
	}
}

func TestMessageRepositoryStoresProviderError(t *testing.T) {
	db := newMessageTestDB(t)
	repo := repository.NewMessageRepository(db)

	message := domain.Message{
		ID:          uuid.New(),
		ToEmail:     "dono@teste.com",
		Subject:     "Recuperação de senha — Storager",
		HTMLContent: "<p>Olá</p>",
		TextContent: "Olá",
		Status:      domain.MessageStatusPending,
	}

	if err := repo.Create(message); err != nil {
		t.Fatalf("Create() retornou erro: %v", err)
	}

	providerError := "Brevo respondeu com status 400: sender not valid"
	if err := repo.MarkError(message.ID, providerError); err != nil {
		t.Fatalf("MarkError() retornou erro: %v", err)
	}

	var stored domain.Message
	if err := db.First(&stored, "id = ?", message.ID).Error; err != nil {
		t.Fatalf("mensagem não foi encontrada após erro: %v", err)
	}

	if stored.Status != domain.MessageStatusError {
		t.Errorf("status deveria ser error, obteve %s", stored.Status)
	}

	if stored.ErrorMessage != providerError {
		t.Errorf("error_message inesperada: %q", stored.ErrorMessage)
	}

	if stored.SentAt != nil {
		t.Error("mensagem com erro não deveria registrar sent_at")
	}
}
