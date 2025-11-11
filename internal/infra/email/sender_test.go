package email

import (
	"errors"
	"net/smtp"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"github.com/erickGoJi/stori-challenge/internal/domain"
	mock_email "github.com/erickGoJi/stori-challenge/test/mock/email"
)

var (
	smtpHostVal = "smtp.test.com"
	smtpPortVal = "587"
	smtpUserVal = "testuser"
	smtpPassVal = "testpass"
	smtpFromVal = "testfrom"
)

func TestWhenLoadConfigIsCalledThenReturnExpectedBehaviors(t *testing.T) {
	// Arrange
	log := zap.NewExample().Sugar()
	testCases := []struct {
		desc    string
		err     error
		path    string
		smtp    SMTPConfig
		want    *SMTPConfig
		wantErr bool
		withEnv bool
	}{
		{
			desc: "with valid environment variables",
			want: func() *SMTPConfig {
				return &SMTPConfig{
					Host: smtpHostVal,
					Port: smtpPortVal,
					User: smtpUserVal,
					Pass: smtpPassVal,
					From: smtpFromVal,
				}
			}(),
			wantErr: false,
			withEnv: true,
		},
		{
			desc:    "with invalid file path",
			path:    "invalid/path/config.json",
			want:    func() *SMTPConfig { return nil }(),
			wantErr: true,
			withEnv: false,
			err:     os.ErrNotExist,
		},
		{
			desc:    "with invalid config file",
			path:    "testdata/email/unmarshal_config.json",
			want:    func() *SMTPConfig { return nil }(),
			wantErr: true,
			withEnv: false,
			err:     os.ErrInvalid,
		},
		{
			desc: "with valid config file",
			path: "testdata/email/valid_config.json",
			want: func() *SMTPConfig {
				return &SMTPConfig{
					Host: smtpHostVal,
					Port: smtpPortVal,
					User: smtpUserVal,
					Pass: smtpPassVal,
					From: smtpFromVal,
				}
			}(),
			wantErr: false,
			withEnv: false,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			// Arrange
			if tC.withEnv {
				setupEnv(t)
			}
			// Act
			got, err := LoadConfig(log, tC.path)
			// Assert
			if tC.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSendSummaryEmail(t *testing.T) {
	// Arrange
	mockSummary := domain.AccountSummary{
		TotalBalance: 1000.50,
		MonthlyData: []domain.MonthlySummary{
			{
				MontName:         "January",
				TransactionCount: 10,
				AvgCredit:        500.25,
				AvgDebit:         200.75,
			},
		},
	}
	mockRecipient := "test@example.com"

	testCases := []struct {
		desc          string
		setupMocks    func() (SMTPClient, AuthProvider)
		expectedError bool
	}{
		{
			desc: "with successful email send",
			setupMocks: func() (SMTPClient, AuthProvider) {
				mockSMTP := &mock_email.MockSMTPClient{
					SendMailFunc: func(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
						return nil
					},
				}
				mockAuth := &mock_email.MockAuthProvider{
					PlainAuthFunc: func(identity, username, password, host string) smtp.Auth {
						return nil
					},
				}
				return mockSMTP, mockAuth
			},
			expectedError: false,
		},
		{
			desc: "with smtp send mail error",
			setupMocks: func() (SMTPClient, AuthProvider) {
				mockSMTP := &mock_email.MockSMTPClient{
					SendMailFunc: func(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
						return errors.New("smtp connection failed")
					},
				}
				mockAuth := &mock_email.MockAuthProvider{
					PlainAuthFunc: func(identity, username, password, host string) smtp.Auth {
						return nil
					},
				}
				return mockSMTP, mockAuth
			},
			expectedError: true,
		},
	}

	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			// Setup
			smtpClient, authProvider := tC.setupMocks()
			es := initializeEmailWithMocks(t, smtpClient, authProvider)

			// Act
			err := es.SendSummaryEmail(mockSummary, mockRecipient)

			// Assert
			if tC.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func initializeEmailWithMocks(t *testing.T, smtpClient SMTPClient, authProvider AuthProvider) *EmailSender {
	setupEnv(t)
	log := zap.NewExample().Sugar()

	return &EmailSender{
		Logger: log,
		SmtpConfig: &SMTPConfig{
			Host: smtpHostVal,
			Port: smtpPortVal,
			User: smtpUserVal,
			Pass: smtpPassVal,
			From: smtpFromVal,
		},
		template:     templateFile,
		logo:         logoFile,
		smtpClient:   smtpClient,
		authProvider: authProvider,
	}
}

func setupEnv(t *testing.T) {
	t.Setenv(smtpHostEnv, smtpHostVal)
	t.Setenv(smtpPortEnv, smtpPortVal)
	t.Setenv(smtpUserEnv, smtpUserVal)
	t.Setenv(smtpPassEnv, smtpPassVal)
	t.Setenv(smtpFromEnv, smtpFromVal)
}
