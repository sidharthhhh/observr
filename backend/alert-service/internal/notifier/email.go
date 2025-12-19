package notifier

import (
	"fmt"
	"net/smtp"
	"os"

	"github.com/rs/zerolog/log"
)

type Notifier struct {
	Host     string
	Port     string
	User     string
	Password string
}

func NewNotifier() *Notifier {
	return &Notifier{
		Host:     os.Getenv("SMTP_HOST"),
		Port:     os.Getenv("SMTP_PORT"),
		User:     os.Getenv("SMTP_USER"),
		Password: os.Getenv("SMTP_PASS"),
	}
}

func (n *Notifier) SendEmail(to, subject, body string) error {
	log.Info().Str("to", to).Str("subject", subject).Msg("Sending email alert")

	// Mock sending if no auth provided to prevent errors during dev
	if n.User == "" || n.Password == "" {
		log.Warn().Msg("SMTP credentials missing, skipping actual email send (Mock Mode)")
		return nil
	}

	auth := smtp.PlainAuth("", n.User, n.Password, n.Host)
	addr := fmt.Sprintf("%s:%s", n.Host, n.Port)

	msg := []byte(fmt.Sprintf("To: %s\r\nSubject: %s\r\n\r\n%s\r\n", to, subject, body))

	err := smtp.SendMail(addr, auth, n.User, []string{to}, msg)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
