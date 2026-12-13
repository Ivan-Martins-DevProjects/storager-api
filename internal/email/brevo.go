package email

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
)

const brevoEmailEndpoint = "https://api.brevo.com/v3/smtp/email"

// BrevoSender envia e-mails transacionais pela API v3 da Brevo.
type BrevoSender struct {
	apiKey      string
	senderEmail string
	senderName  string
	client      *http.Client
}

func NewBrevoSender(apiKey, senderEmail, senderName string) *BrevoSender {
	name := strings.TrimSpace(senderName)
	if name == "" {
		name = "Storager"
	}

	return &BrevoSender{
		apiKey:      strings.TrimSpace(apiKey),
		senderEmail: strings.TrimSpace(senderEmail),
		senderName:  name,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// Send envia uma mensagem previamente persistida na tabela messages.
func (s *BrevoSender) Send(message domain.Message) error {
	if s.apiKey == "" {
		return fmt.Errorf("BREVO_API_KEY não configurada")
	}

	if s.senderEmail == "" {
		return fmt.Errorf("BREVO_SENDER_EMAIL não configurado")
	}

	payload := brevoEmailRequest{
		Sender: brevoContact{
			Name:  s.senderName,
			Email: s.senderEmail,
		},
		To: []brevoContact{
			{
				Name:  strings.TrimSpace(message.ToName),
				Email: strings.TrimSpace(message.ToEmail),
			},
		},
		Subject:     message.Subject,
		HTMLContent: message.HTMLContent,
		TextContent: message.TextContent,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("erro ao montar e-mail: %w", err)
	}

	request, err := http.NewRequest(http.MethodPost, brevoEmailEndpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("erro ao criar requisição para a Brevo: %w", err)
	}

	request.Header.Set("accept", "application/json")
	request.Header.Set("api-key", s.apiKey)
	request.Header.Set("content-type", "application/json")

	response, err := s.client.Do(request)
	if err != nil {
		return fmt.Errorf("erro ao enviar e-mail pela Brevo: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return fmt.Errorf("Brevo respondeu com status %d: %s", response.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	return nil
}

type brevoEmailRequest struct {
	Sender      brevoContact   `json:"sender"`
	To          []brevoContact `json:"to"`
	Subject     string         `json:"subject"`
	HTMLContent string         `json:"htmlContent"`
	TextContent string         `json:"textContent"`
}

type brevoContact struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email"`
}
