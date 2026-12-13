package email

import (
	"fmt"
	"html"
	"strings"

	"github.com/google/uuid"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
)

// NewPasswordResetMessage monta (e ainda não envia) o e-mail de recuperação
// de senha que será persistido na tabela messages com status pending.
func NewPasswordResetMessage(toEmail, toName, resetURL string) domain.Message {
	name := strings.TrimSpace(toName)

	return domain.Message{
		ID:          uuid.New(),
		ToEmail:     strings.TrimSpace(toEmail),
		ToName:      name,
		Subject:     "Recuperação de senha — Storager",
		HTMLContent: passwordResetHTML(name, resetURL),
		TextContent: passwordResetText(name, resetURL),
		Status:      domain.MessageStatusPending,
	}
}

func passwordResetText(name, resetURL string) string {
	greeting := name
	if greeting == "" {
		greeting = "Olá"
	}

	return fmt.Sprintf(
		"%s,\n\nRecebemos uma solicitação para redefinir a senha da sua conta no Storager.\n\n"+
			"Acesse o link abaixo para criar uma nova senha (válido por 15 minutos):\n%s\n\n"+
			"Se você não solicitou a recuperação, ignore este e-mail. Sua senha atual continua válida.\n",
		greeting,
		resetURL,
	)
}

func passwordResetHTML(name, resetURL string) string {
	greeting := name
	if greeting == "" {
		greeting = "Olá"
	}

	safeName := html.EscapeString(greeting)
	safeURL := html.EscapeString(resetURL)

	return fmt.Sprintf(`<!doctype html>
<html lang="pt-BR">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Recuperação de senha — Storager</title>
  </head>
  <body style="margin:0;padding:0;background-color:#f5f3ee;font-family:Arial,Helvetica,sans-serif;color:#1a2e23;">
    <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="background-color:#f5f3ee;padding:32px 16px;">
      <tr>
        <td align="center">
          <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="max-width:560px;background-color:#ffffff;border-radius:12px;padding:32px;">
            <tr>
              <td>
                <p style="margin:0 0 8px;font-size:13px;letter-spacing:0.08em;text-transform:uppercase;color:#c4704b;font-weight:bold;">Storager</p>
                <h1 style="margin:0 0 16px;font-size:24px;line-height:1.25;color:#1b3a2d;">Recuperação de senha</h1>
                <p style="margin:0 0 16px;font-size:16px;line-height:1.6;color:#5c7a6b;">Olá, %s.</p>
                <p style="margin:0 0 24px;font-size:16px;line-height:1.6;color:#5c7a6b;">
                  Recebemos uma solicitação para redefinir a senha da sua conta. Clique no botão abaixo para criar uma nova senha.
                </p>
                <p style="margin:0 0 24px;">
                  <a href="%s" style="display:inline-block;background-color:#1b3a2d;color:#f5f3ee;text-decoration:none;font-size:16px;font-weight:bold;padding:14px 24px;border-radius:8px;">
                    Redefinir senha
                  </a>
                </p>
                <p style="margin:0 0 8px;font-size:14px;line-height:1.6;color:#5c7a6b;">
                  Este link é válido por 15 minutos e só pode ser usado uma vez.
                </p>
                <p style="margin:0 0 24px;font-size:14px;line-height:1.6;color:#5c7a6b;">
                  Se o botão não funcionar, copie e cole o endereço abaixo no navegador:
                </p>
                <p style="margin:0 0 24px;font-size:13px;line-height:1.6;color:#c4704b;word-break:break-all;">%s</p>
                <p style="margin:0;font-size:14px;line-height:1.6;color:#8fa69a;">
                  Se você não solicitou a recuperação, ignore este e-mail. Sua senha atual continua válida.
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
