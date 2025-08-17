package services

import (
	"crypto/tls"
	"fmt"
	"log"

	"bank-api/internal/config"
	mail "github.com/go-mail/mail/v2"
)

type EmailService struct {
	dialer *mail.Dialer
	from   string
}

func NewEmailService(cfg *config.Config) *EmailService {
	d := mail.NewDialer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass)
	d.TLSConfig = &tls.Config{
		ServerName:         cfg.SMTPHost,
		InsecureSkipVerify: false,
	}
	return &EmailService{
		dialer: d,
		from:   cfg.SMTPUser,
	}
}

func (s *EmailService) SendPaymentNotification(to string, amount float64) error {
	subject := "Платеж успешно проведен"
	body := fmt.Sprintf(`
        <h1>Спасибо за оплату!</h1>
        <p>Сумма: <strong>%.2f RUB</strong></p>
        <small>Это автоматическое уведомление</small>
    `, amount)

	m := mail.NewMessage()
	m.SetHeader("From", s.from)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body)

	if err := s.dialer.DialAndSend(m); err != nil {
		log.Printf("SMTP error: %v", err)
		return fmt.Errorf("email sending failed: %w", err)
	}
	log.Printf("Email sent to %s", to)
	return nil
}
