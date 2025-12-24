package email

import (
	"fmt"
	"net/smtp"
)

// EmailService handles email sending
type EmailService struct {
	host     string
	port     int
	username string
	password string
	from     string
}

// NewEmailService creates a new email service
func NewEmailService(host string, port int, username, password, from string) *EmailService {
	return &EmailService{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
	}
}

// SendInvitation sends an invitation email with temporary password
func (s *EmailService) SendInvitation(toEmail, tempPassword, loginURL string) error {
	auth := smtp.PlainAuth("", s.username, s.password, s.host)
	addr := fmt.Sprintf("%s:%d", s.host, s.port)

	subject := "Subject: Welcome to Observr - Your Account Credentials\n"
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Welcome to Observr!</h2>
			<p>You have been invited to join an organization on Observr.</p>
			<p>Your temporary password is: <strong>%s</strong></p>
			<p>Please log in at: <a href="%s">%s</a></p>
			<p>We recommend changing your password immediately after logging in.</p>
		</body>
		</html>
	`, tempPassword, loginURL, loginURL)

	msg := []byte(subject + mime + body)

	if err := smtp.SendMail(addr, auth, s.from, []string{toEmail}, msg); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
