package email

import (
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Ivan-Martins-DevProjects/RepoControl/internal/domain"
)

type NotificationDetails struct {
	OrganizationName string
	ActorName        string
	ProcessName      string
	ItemName         string
	CategoryName     string
	Direction        domain.MovementDirection
	Quantity         int
	ItemsCount       int
	Items            []NotificationItem
	OccurredAt       time.Time
	ProcessFinalized bool
}

type NotificationItem struct {
	Name     string
	Category string
	Quantity int
}

type notificationRow struct {
	Label string
	Value string
}

type notificationContent struct {
	Badge          string
	Title          string
	Subtitle       string
	HighlightLabel string
	HighlightValue string
	Quantity       string
	QuantityLabel  string
	Sign           string
	Accent         string
	AccentBg       string
	Items          []NotificationItem
	Rows           []notificationRow
}

// NewNotificationMessage monta (e ainda não envia) o e-mail de um evento de
// estoque que será persistido na tabela messages.
func NewNotificationMessage(
	notificationType domain.NotificationType,
	toEmail, toName string,
	details NotificationDetails,
) domain.Message {
	subject := notificationSubject(notificationType, details)
	organizationName := strings.TrimSpace(details.OrganizationName)
	if organizationName == "" {
		organizationName = "Storager"
	}

	return domain.Message{
		ID:          uuid.New(),
		ToEmail:     strings.TrimSpace(toEmail),
		ToName:      strings.TrimSpace(toName),
		Subject:     subject,
		HTMLContent: notificationHTML(notificationType, details, organizationName, subject),
		TextContent: notificationText(notificationType, details, organizationName),
		Status:      domain.MessageStatusPending,
	}
}

func notificationSubject(notificationType domain.NotificationType, details NotificationDetails) string {
	organizationName := strings.TrimSpace(details.OrganizationName)
	if organizationName == "" {
		organizationName = "Storager"
	}

	switch notificationType {
	case domain.NotificationProcessEntry:
		if details.ProcessFinalized {
			return fmt.Sprintf("Processo de entrada finalizado — %s", organizationName)
		}
		return fmt.Sprintf("Novo processo de entrada — %s", organizationName)
	case domain.NotificationProcessExit:
		if details.ProcessFinalized {
			return fmt.Sprintf("Processo de saída finalizado — %s", organizationName)
		}
		return fmt.Sprintf("Novo processo de saída — %s", organizationName)
	case domain.NotificationItemEntry:
		if details.ProcessFinalized {
			return fmt.Sprintf("Entradas de itens confirmadas — %s", organizationName)
		}
		return fmt.Sprintf("Entrada de item — %s", organizationName)
	case domain.NotificationItemExit:
		if details.ProcessFinalized {
			return fmt.Sprintf("Retiradas de itens confirmadas — %s", organizationName)
		}
		return fmt.Sprintf("Retirada de item — %s", organizationName)
	default:
		return fmt.Sprintf("Notificação — %s", organizationName)
	}
}

func notificationBody(notificationType domain.NotificationType, details NotificationDetails) (string, string) {
	directionLabel := "entrada"
	if details.Direction == domain.MovementExit {
		directionLabel = "saída"
	}

	actor := strings.TrimSpace(details.ActorName)
	if actor == "" {
		actor = "Um usuário"
	}

	switch notificationType {
	case domain.NotificationProcessEntry, domain.NotificationProcessExit:
		if details.ProcessFinalized {
			return finalizedProcessBody(details, directionLabel, actor),
				"Um processo de contagem foi finalizado e as movimentações de estoque foram aplicadas."
		}

		processName := strings.TrimSpace(details.ProcessName)
		if processName == "" {
			processName = "Processo sem nome"
		}

		return fmt.Sprintf(
				"Um novo processo de contagem de %s foi criado.\n\nProcesso: %s\nResponsável: %s\n",
				directionLabel,
				processName,
				actor,
			), fmt.Sprintf(
				"Um novo processo de contagem de %s foi criado.",
				directionLabel,
			)
	case domain.NotificationItemEntry, domain.NotificationItemExit:
		itemName := strings.TrimSpace(details.ItemName)
		if itemName == "" {
			itemName = "Item sem nome"
		}

		categoryName := strings.TrimSpace(details.CategoryName)
		if categoryName == "" {
			categoryName = "Sem categoria"
		}

		return fmt.Sprintf(
				"Uma movimentação individual de %s foi registrada.\n\nItem: %s\nCategoria: %s\nQuantidade: %d\nResponsável: %s\n",
				directionLabel,
				itemName,
				categoryName,
				details.Quantity,
				actor,
			), fmt.Sprintf(
				"Uma movimentação individual de %s foi registrada para o item %s.",
				directionLabel,
				itemName,
			)
	default:
		return "Uma movimentação de estoque foi registrada.", "Uma movimentação de estoque foi registrada."
	}
}

func finalizedProcessBody(details NotificationDetails, directionLabel, actor string) string {
	processName := strings.TrimSpace(details.ProcessName)
	if processName == "" {
		processName = "Processo sem nome"
	}

	var itemsText strings.Builder
	if len(details.Items) > 0 {
		itemsText.WriteString("\nItens:\n")
		for _, item := range details.Items {
			category := strings.TrimSpace(item.Category)
			if category == "" {
				category = "Sem categoria"
			}

			fmt.Fprintf(&itemsText, "- %s (%s): %d\n", item.Name, category, item.Quantity)
		}
	}

	return fmt.Sprintf(
		"Um processo de contagem foi finalizado e as movimentações de estoque foram aplicadas.\n\n"+
			"Processo: %s\nItens movimentados: %d\nQuantidade total: %d\nSentido: %s\nFinalizado por: %s\n%s",
		processName,
		details.ItemsCount,
		details.Quantity,
		directionLabel,
		actor,
		itemsText.String(),
	)
}

func notificationText(
	notificationType domain.NotificationType,
	details NotificationDetails,
	organizationName string,
) string {
	plainBody, _ := notificationBody(notificationType, details)

	occurredAt := details.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now()
	}

	return fmt.Sprintf(
		"%s\n\nOrganização: %s\nData: %s\n\n"+
			"Você recebeu este e-mail porque está inscrito nas notificações de %s no Storager.\n",
		plainBody,
		organizationName,
		occurredAt.Format("02/01/2006 15:04"),
		strings.ToLower(notificationType.Label()),
	)
}

func notificationHTML(
	notificationType domain.NotificationType,
	details NotificationDetails,
	organizationName string,
	subject string,
) string {
	content := buildNotificationContent(notificationType, details)

	occurredAt := details.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now()
	}

	var rows strings.Builder
	for index, row := range content.Rows {
		border := "border-bottom:1px solid #eceae5;"
		if index == len(content.Rows)-1 {
			border = ""
		}

		fmt.Fprintf(
			&rows,
			`<tr><td style="padding:12px 0;%sfont-size:13px;color:#8fa69a;">%s</td><td align="right" style="padding:12px 0;%sfont-size:13px;font-weight:bold;color:#1a2e23;">%s</td></tr>`,
			border,
			html.EscapeString(row.Label),
			border,
			html.EscapeString(row.Value),
		)
	}

	quantityBlock := ""
	if content.Quantity != "" {
		quantityBlock = fmt.Sprintf(
			`<td align="right" valign="top" style="padding:20px 22px;white-space:nowrap;">
                <p style="margin:0;font-size:30px;line-height:1;font-weight:bold;color:%s;">%s</p>
                <p style="margin:6px 0 0;font-size:10px;line-height:1.4;color:%s;text-transform:uppercase;letter-spacing:0.06em;">%s</p>
              </td>`,
			content.Accent,
			html.EscapeString(content.Quantity),
			content.Accent,
			html.EscapeString(content.QuantityLabel),
		)
	}

	itemsBlock := ""
	if len(content.Items) > 0 {
		var itemRows strings.Builder
		for index, item := range content.Items {
			border := "border-bottom:1px solid #eceae5;"
			if index == len(content.Items)-1 {
				border = ""
			}

			category := strings.TrimSpace(item.Category)
			if category == "" {
				category = "Sem categoria"
			}

			fmt.Fprintf(
				&itemRows,
				`<tr>
                  <td style="padding:10px 0;%sfont-size:14px;color:#1a2e23;">
                    <strong style="font-size:14px;">%s</strong><br />
                    <span style="font-size:11px;color:#8fa69a;">%s</span>
                  </td>
                  <td align="right" valign="top" style="padding:10px 0;%sfont-size:15px;font-weight:bold;color:%s;white-space:nowrap;">%s%d</td>
                </tr>`,
				border,
				html.EscapeString(item.Name),
				html.EscapeString(category),
				border,
				content.Accent,
				content.Sign,
				item.Quantity,
			)
		}

		itemsBlock = fmt.Sprintf(
			`<tr>
              <td style="padding:20px 32px 0;">
                <p style="margin:0 0 8px;font-size:11px;letter-spacing:0.08em;text-transform:uppercase;color:#8fa69a;font-weight:bold;">Itens movimentados</p>
                <table role="presentation" width="100%%" cellpadding="0" cellspacing="0">
                  %s
                </table>
              </td>
            </tr>`,
			itemRows.String(),
		)
	}

	template := `<!doctype html>
<html lang="pt-BR">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>{{SUBJECT}}</title>
  </head>
  <body style="margin:0;padding:0;background-color:#f5f3ee;font-family:Arial,Helvetica,sans-serif;color:#1a2e23;">
    <div style="display:none;max-height:0;overflow:hidden;opacity:0;">{{SUBJECT}}</div>
    <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background-color:#f5f3ee;padding:32px 16px;">
      <tr>
        <td align="center">
          <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:600px;background-color:#ffffff;border-radius:16px;overflow:hidden;box-shadow:0 8px 24px rgba(26,46,35,0.10);">
            <tr>
              <td style="height:6px;background-color:{{ACCENT}};font-size:0;line-height:0;">&nbsp;</td>
            </tr>
            <tr>
              <td style="padding:28px 32px 0;">
                <table role="presentation" width="100%" cellpadding="0" cellspacing="0">
                  <tr>
                    <td valign="top">
                      <p style="margin:0;font-size:11px;letter-spacing:0.16em;text-transform:uppercase;color:#c4704b;font-weight:bold;">Storager</p>
                      <p style="margin:5px 0 0;font-size:15px;font-weight:bold;color:#1b3a2d;">{{ORGANIZATION}}</p>
                    </td>
                    <td align="right" valign="top">
                      <span style="display:inline-block;padding:6px 12px;border-radius:999px;background-color:{{ACCENT_BG}};color:{{ACCENT}};font-size:11px;font-weight:bold;letter-spacing:0.08em;text-transform:uppercase;">
                        {{BADGE}}
                      </span>
                    </td>
                  </tr>
                </table>
              </td>
            </tr>
            <tr>
              <td style="padding:26px 32px 8px;">
                <p style="margin:0 0 6px;font-size:12px;letter-spacing:0.08em;text-transform:uppercase;color:#8fa69a;font-weight:bold;">{{SUBTITLE}}</p>
                <h1 style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:26px;line-height:1.2;color:#1b3a2d;">{{TITLE}}</h1>
              </td>
            </tr>
            <tr>
              <td style="padding:14px 32px 0;">
                <table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background-color:{{ACCENT_BG}};border-radius:12px;">
                  <tr>
                    <td valign="top" style="padding:20px 22px;">
                      <p style="margin:0 0 6px;font-size:10px;letter-spacing:0.08em;text-transform:uppercase;color:{{ACCENT}};font-weight:bold;">{{HIGHLIGHT_LABEL}}</p>
                      <p style="margin:0;font-size:20px;line-height:1.3;font-weight:bold;color:#1b3a2d;">{{HIGHLIGHT_VALUE}}</p>
                    </td>
                    {{QUANTITY_BLOCK}}
                  </tr>
                </table>
              </td>
            </tr>
            {{ITEMS_BLOCK}}
            <tr>
              <td style="padding:22px 32px 0;">
                <table role="presentation" width="100%" cellpadding="0" cellspacing="0">
                  {{ROWS}}
                </table>
              </td>
            </tr>
            <tr>
              <td style="padding:22px 32px 28px;">
                <p style="margin:0;font-size:12px;line-height:1.6;color:#8fa69a;">
                  Você recebeu este e-mail porque está inscrito nas notificações de
                  <strong style="color:#5c7a6b;">{{NOTIFICATION_TYPE}}</strong> da organização
                  <strong style="color:#5c7a6b;">{{ORGANIZATION}}</strong> no Storager.
                </p>
              </td>
            </tr>
              </td>
            </tr>
          </table>
        </td>
      </tr>
    </table>
  </body>
</html>`

	replacer := strings.NewReplacer(
		"{{SUBJECT}}", html.EscapeString(subject),
		"{{ORGANIZATION}}", html.EscapeString(organizationName),
		"{{BADGE}}", html.EscapeString(content.Badge),
		"{{TITLE}}", html.EscapeString(content.Title),
		"{{SUBTITLE}}", html.EscapeString(content.Subtitle),
		"{{HIGHLIGHT_LABEL}}", html.EscapeString(content.HighlightLabel),
		"{{HIGHLIGHT_VALUE}}", html.EscapeString(content.HighlightValue),
		"{{QUANTITY_BLOCK}}", quantityBlock,
		"{{ITEMS_BLOCK}}", itemsBlock,
		"{{ROWS}}", rows.String(),
		"{{ACCENT}}", content.Accent,
		"{{ACCENT_BG}}", content.AccentBg,
		"{{NOTIFICATION_TYPE}}", html.EscapeString(strings.ToLower(notificationType.Label())),
	)

	return replacer.Replace(template)
}

func buildNotificationContent(
	notificationType domain.NotificationType,
	details NotificationDetails,
) notificationContent {
	occurredAt := details.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now()
	}

	actor := strings.TrimSpace(details.ActorName)
	if actor == "" {
		actor = "Não informado"
	}

	isExit := details.Direction == domain.MovementExit
	directionLabel := "Entrada"
	accent := "#2d8b57"
	accentBg := "#ecf7f0"
	quantitySign := "+"
	quantityLabel := "adicionado ao estoque"

	if isExit {
		directionLabel = "Saída"
		accent = "#c44b4b"
		accentBg = "#fdf0f0"
		quantitySign = "-"
		quantityLabel = "removido do estoque"
	}

	dateLabel := occurredAt.Format("02/01/2006 às 15:04")
	content := notificationContent{
		Badge:    strings.ToUpper(directionLabel),
		Sign:     quantitySign,
		Accent:   accent,
		AccentBg: accentBg,
	}

	switch notificationType {
	case domain.NotificationProcessEntry, domain.NotificationProcessExit:
		processName := strings.TrimSpace(details.ProcessName)
		if processName == "" {
			processName = "Processo sem nome"
		}

		if details.ProcessFinalized {
			content.Title = "Processo finalizado"
			content.Subtitle = "Movimentações aplicadas ao estoque"
			content.HighlightLabel = "Processo"
			content.HighlightValue = processName
			content.Quantity = fmt.Sprintf("%s%d", quantitySign, details.Quantity)
			content.QuantityLabel = "saldo total movimentado"
			content.Items = details.Items
			content.Rows = []notificationRow{
				{Label: "Itens movimentados", Value: fmt.Sprintf("%d", details.ItemsCount)},
				{Label: "Movimentação", Value: directionLabel},
				{Label: "Responsável", Value: actor},
				{Label: "Data e hora", Value: dateLabel},
			}
			break
		}

		content.Title = fmt.Sprintf("Novo processo de %s", strings.ToLower(directionLabel))
		content.Subtitle = "Processo de contagem criado"
		content.HighlightLabel = "Processo"
		content.HighlightValue = processName
		content.Rows = []notificationRow{
			{Label: "Movimentação", Value: directionLabel},
			{Label: "Responsável", Value: actor},
			{Label: "Data e hora", Value: dateLabel},
			{Label: "Status", Value: "Aguardando contagem"},
		}
	case domain.NotificationItemEntry, domain.NotificationItemExit:
		itemName := strings.TrimSpace(details.ItemName)
		if itemName == "" {
			itemName = "Item sem nome"
		}

		categoryName := strings.TrimSpace(details.CategoryName)
		if categoryName == "" {
			categoryName = "Sem categoria"
		}

		content.Title = fmt.Sprintf("%s registrada", directionLabel)
		content.Subtitle = "Movimentação individual de estoque"
		content.HighlightLabel = "Item"
		content.HighlightValue = itemName
		content.Quantity = fmt.Sprintf("%s%d", quantitySign, details.Quantity)
		content.QuantityLabel = quantityLabel
		content.Rows = []notificationRow{
			{Label: "Categoria", Value: categoryName},
			{Label: "Movimentação", Value: directionLabel},
			{Label: "Responsável", Value: actor},
			{Label: "Data e hora", Value: dateLabel},
		}
	default:
		content.Title = "Movimentação de estoque"
		content.Subtitle = "Notificação"
		content.HighlightLabel = "Evento"
		content.HighlightValue = "Movimentação registrada"
		content.Rows = []notificationRow{
			{Label: "Responsável", Value: actor},
			{Label: "Data e hora", Value: dateLabel},
		}
	}

	return content
}
