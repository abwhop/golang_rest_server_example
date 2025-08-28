package service

import (
	"context"
	"email-send/internal/model"
	"errors"
)

var (
	ErrUserNotFound   = errors.New("user not found")
	ErrGetUser        = errors.New("user not found")
	ErrSystemNotFound = errors.New("system not found")
	ErrSendEmail      = errors.New("send email failed")
)

// MailService реализация интерфейса MailService
type MailService struct {
	userRepo   IUserRepository
	mailRepo   IMailRepository
	systemRepo ISystemRepository
}

// ISystemRepository  интерфейс для работы с данными систем
type ISystemRepository interface {
	GetSystemEmailByName(ctx context.Context, systemName string) (*model.System, error)
}

// IMailRepository интерфейс для работы с отправкой почты
type IMailRepository interface {
	SendMessage(ctx context.Context, message model.MailMessage) error
}

// IUserRepository  интерфейс для работы с данными пользователей
type IUserRepository interface {
	GetUserEmail(ctx context.Context, userName string) (*model.User, error)
}

// NewMailService создает новый экземпляр сервиса благодарностей
func NewMailService(userRepo IUserRepository, repository IMailRepository, systemRepo ISystemRepository) *MailService {
	return &MailService{
		userRepo,
		repository,
		systemRepo,
	}
}

// SendMailToUser  получает список благодарностей пользователя
func (s *MailService) SendMailToUser(ctx context.Context, message *model.IncomingMessage) error {
	var (
		user   *model.User
		err    error
		system *model.System
	)

	if user, err = s.userRepo.GetUserEmail(ctx, message.ToUserName); err != nil {
		return ErrGetUser
	}
	if user == nil {
		return ErrUserNotFound
	}
	if system, err = s.systemRepo.GetSystemEmailByName(ctx, message.FromSystemName); err != nil {
		return ErrSystemNotFound
	}

	if err = s.mailRepo.SendMessage(ctx, model.MailMessage{
		Subject:   message.Subject,
		Body:      message.Body,
		FromEmail: system.SystemEmail,
		FromName:  system.SystemName,
		ToEmail:   user.Email,
		ToName:    user.LastName + " " + user.FirstName,
	}); err != nil {
		return ErrSendEmail
	}
	return nil
}
