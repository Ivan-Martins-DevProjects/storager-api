package email

import (
	"fmt"
	"html"
	"strings"

	"github.com/google/uuid"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
)

// NewEmailVerificationMessage monta (e ainda não envia) o e-mail de
// confirmação de cadastro que será persistido na tabela messages.
func NewEmailVerificationMessage(toEmail, toName, verifyURL string) domain.Message {
	name := strings.TrimSpace(toName)

	return domain.Message{
		ID:          uuid.New(),
		ToEmail:     strings.TrimSpace(toEmail),
		ToName:      name,
		Subject:     "Confirme seu e-mail — Storager",
		HTMLContent: emailVerificationHTML(name, verifyURL),
		TextContent: emailVerificationText(name, verifyURL),
		Status:      domain.MessageStatusPending,
	}
}

func emailVerificationText(name, verifyURL string) string {
	greeting := name
	if greeting == "" {
		greeting = "Olá"
	}

	return fmt.Sprintf(
		"%s,\n\nBem-vindo(a) ao Storager!\n\n"+
			"Confirme seu e-mail para ativar sua conta acessando o link abaixo (válido por 24 horas):\n%s\n\n"+
			"Se você não fez esse cadastro, ignore este e-mail.\n",
		greeting,
		verifyURL,
	)
}

func emailVerificationHTML(name, verifyURL string) string {
	greeting := name
	if greeting == "" {
		greeting = "Olá"
	}

	safeName := html.EscapeString(greeting)
	safeURL := html.EscapeString(verifyURL)

	return fmt.Sprintf(`<!doctype html>
<html lang="pt-BR">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Confirme seu e-mail — Storager</title>
  </head>
  <body style="margin:0;padding:0;background-color:#f5f3ee;font-family:Arial,Helvetica,sans-serif;color:#1a2e23;">
    <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="background-color:#f5f3ee;padding:32px 16px;">
      <tr>
        <td align="center">
          <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="max-width:560px;background-color:#ffffff;border-radius:12px;padding:32px;">
            <tr>
              <td>
                <p style="margin:0 0 8px;font-size:13px;letter-spacing:0.08em;text-transform:uppercase;color:#c4704b;font-weight:bold;">Storager</p>
                <h1 style="margin:0 0 16px;font-size:24px;line-height:1.25;color:#1b3a2d;">Confirme seu e-mail</h1>
                <p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#5c7a6b;">Olá, %s.</p>
                <p style="margin:0 0 24px;font-size:16px;line-height:1.6;color:#5c7a6b;">
                  Seu cadastro no Storager foi criado. Confirme o e-mail abaixo para ativar sua conta e poder entrar no sistema.
                </p>
                <p style="margin:0 0 24px;">
                  <a href="%s" style="display:inline-block;background-color:#1b3a2d;color:#f5f3ee;text-decoration:none;font-size:16px;font-weight:bold;padding:14px 24px;border-radius:8px;">
                    Confirmar e-mail
                  </a>
                </p>
                <p style="margin:0 0 8px;font-size:14px;line-height:1.6;color:#5c7a6b;">
                  Este link é válido por 24 horas e só pode ser usado uma vez.
                </p>
                <p style="margin:0 0 24px;font-size:14px;line-height:1.6;color:#5c7a6b;">
                  Se o botão não funcionar, copie e cole o endereço abaixo no navegador:
                </p>
                <p style="margin:0 0 24px;font-size:13px;line-height:1.6;color:#c4704b;word-break:break-all;">%s</p>
                <p style="margin:0;font-size:14px;line-height:1.6;color:#8fa69a;">
                  Se você não fez esse cadastro, ignore este e-mail.
                </p>
              </td>
            </tr>
          </table>
        </td>
      </tr>
    </table>
  </body>
</html>`, safeName, safeURL, safeURL)
}
