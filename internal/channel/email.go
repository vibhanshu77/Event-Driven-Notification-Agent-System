package channel

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"log/slog"
	"notification-agent/internal/domain"

	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

type EmailChannel struct {
	templates map[string]*template.Template
	apiKey    string
}

func NewEmailChannel(apiKey string) *EmailChannel {
	welcomeTmpl := template.Must(template.New("welcome-email").Parse(
		"<h1>Welcome, {{.name}}!</h1><p>Your activation code is : <strong>{{.code}}</strong></p>",
	))

	return &EmailChannel{
		templates: map[string]*template.Template{
			"welcome-email": welcomeTmpl,
		},
		apiKey: apiKey,
	}
}

func (e *EmailChannel) ChannelType() string {
	return "EMAIL"
}

func (e *EmailChannel) Send(ctx context.Context, n *domain.Notification) error {
	tmpl, exists := e.templates[n.TemplateID]
	if !exists {
		return fmt.Errorf("Email template %q not found.", n.TemplateID)
	}

	var body bytes.Buffer
	if err := tmpl.Execute(&body, n.Payload); err != nil {
		return fmt.Errorf("templaterenderingfailed: %w", err)
	}

	from := mail.NewEmail("Notification Agent", "vibhanshuverma.nature@gmail.com")
	subject := "Notification"
	to := mail.NewEmail("User", n.Recipient)
	plainTextContent := body.String()
	htmlContent := body.String()
	message := mail.NewSingleEmail(from, subject, to, plainTextContent, htmlContent)

	client := sendgrid.NewSendClient(e.apiKey)
	response, err := client.Send(message)
	if err != nil {
		return fmt.Errorf("failed to send email via SendGrid: %w", err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("SendGrid rejected email with status %d: %s", response.StatusCode, response.Body)
	}

	slog.Info("Emaildispatched",
		"recipient", n.Recipient,
		"status_code", response.StatusCode,
	)
	return nil
}
