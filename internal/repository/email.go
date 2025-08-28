package repository

import (
	"context"
	"email-send/internal/model"
	"email-send/pkg/smtpemail"
)

type EmailRepo struct {
	sender *smtpemail.EmailSender
}

func NewEmailRepo(sender *smtpemail.EmailSender) *EmailRepo {
	return &EmailRepo{sender}
}

func (e *EmailRepo) SendMessage(ctx context.Context, message model.MailMessage) error {
	return e.sender.SendEmail(ctx, message.FromName, message.FromEmail, message.ToName, message.ToEmail, message.Subject, message.Body)
}
