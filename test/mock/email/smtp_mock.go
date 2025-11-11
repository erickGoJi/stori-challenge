package mock_email

import "net/smtp"

// MockSMTPClient is a mock implementation of SMTPClient
type MockSMTPClient struct {
	SendMailFunc func(addr string, auth smtp.Auth, from string, to []string, msg []byte) error
}

func (m *MockSMTPClient) SendMail(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
	if m.SendMailFunc != nil {
		return m.SendMailFunc(addr, auth, from, to, msg)
	}
	return nil
}

// MockAuthProvider is a mock implementation of AuthProvider
type MockAuthProvider struct {
	PlainAuthFunc func(identity, username, password, host string) smtp.Auth
}

func (m *MockAuthProvider) PlainAuth(identity, username, password, host string) smtp.Auth {
	if m.PlainAuthFunc != nil {
		return m.PlainAuthFunc(identity, username, password, host)
	}
	return nil
}
