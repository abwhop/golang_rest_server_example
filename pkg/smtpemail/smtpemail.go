package smtpemail

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
	"time"
)

// EmailSender представляет отправителя электронных писем.
type EmailSender struct {
	SMTPHost string
	SMTPPort int
	Username string
	Password string
}

// NewEmailSender создает новый экземпляр EmailSender.
func NewEmailSender(host string, port int, username string, password string) *EmailSender {
	return &EmailSender{
		SMTPHost: host,
		SMTPPort: port,
		Username: username,
		Password: password,
	}
}

// SendEmail - отправляет электронное письмо на указанный адрес.
func (es *EmailSender) SendEmail(ctx context.Context, fromName, fromEmail, toName, toEmail, subject, body string) error {
	// Ставим таймаут для выполнения email-отправки, например, 10 секунд.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	ch := make(chan error, 1)

	go func() {
		defer close(ch)
		recipients := strings.Split(toEmail, ",")
		err := smtp.SendMail(
			fmt.Sprintf("%s:%d", es.SMTPHost, es.SMTPPort),
			smtp.PlainAuth("", es.Username, es.Password, es.SMTPHost),
			fromEmail, // Используем только email для аутентификации
			recipients,
			[]byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s", fmt.Sprintf(`"%s" <%s>`, fromName, fromEmail), fmt.Sprintf(`"%s" <%s>`, toName, toEmail), subject, body)),
		)
		ch <- err
	}()

	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("failed to send the email: %w", err)
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
