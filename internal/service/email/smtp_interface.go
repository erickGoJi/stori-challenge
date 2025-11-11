package email

import "net/smtp"

// SMTPClient interface abstracts SMTP operations for testing
type SMTPClient interface {
	SendMail(addr string, auth smtp.Auth, from string, to []string, msg []byte) error
}

// RealSMTPClient implements SMTPClient using the actual smtp package
type RealSMTPClient struct{}

func (r *RealSMTPClient) SendMail(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
	return smtp.SendMail(addr, auth, from, to, msg)
}

// AuthProvider interface abstracts auth creation
type AuthProvider interface {
	PlainAuth(identity, username, password, host string) smtp.Auth
}

// RealAuthProvider implements AuthProvider
type RealAuthProvider struct{}

func (r *RealAuthProvider) PlainAuth(identity, username, password, host string) smtp.Auth {
	return smtp.PlainAuth(identity, username, password, host)
}
