package email

import (
	"errors"
	"net/smtp"
	"testing"
)

func TestSendEmail(t *testing.T) {
	// Create mock SMTP cli|ent
	mockSMTP := &MockSMTPClient{
		SendMailFunc: func(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
			// Verify parameters
			if addr != "smtp.example.com:587" {
				t.Errorf("expected addr smtp.example.com:587, got %s", addr)
			}
			return nil
		},
	}

	// Use the mockSMTP to simulate sending an email
	err := mockSMTP.SendMailFunc("smtp.example.com:587", nil, "from@example.com", []string{"to@example.com"}, []byte("Test message"))
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Create mock auth provider
	_ = &MockAuthProvider{
		PlainAuthFunc: func(identity, username, password, host string) smtp.Auth {
			return nil // Return a mock auth
		},
	}

	// Use mocks in your service/function
	// Example: service := NewEmailService(mockSMTP, mockAuth)
	// service.Send(...)
}

func TestSendEmailError(t *testing.T) {
	// Test error case
	mockSMTP := &MockSMTPClient{
		SendMailFunc: func(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
			return errors.New("connection failed")
		},
	}

	// Simulate sending an email and check the error
	err := mockSMTP.SendMailFunc("smtp.example.com:587", nil, "from@example.com", []string{"to@example.com"}, []byte("Test message"))
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}
