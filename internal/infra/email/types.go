package email

import (
	"github.com/erickGoJi/stori-challenge/internal/domain"
	"go.uber.org/zap"
)

type IEmailSender interface {
	SendSummaryEmail(summary domain.AccountSummary, recipient string) error
}

type EmailSender struct {
	Logger       *zap.SugaredLogger
	SmtpConfig   *SMTPConfig
	template     string
	logo         string
	smtpClient   SMTPClient
	authProvider AuthProvider
}

const (
	smtpHostEnv = "SMTP_HOST"
	smtpPortEnv = "SMTP_PORT"
	smtpUserEnv = "SMTP_USER"
	smtpPassEnv = "SMTP_PASS"
	smtpFromEnv = "SMTP_FROM"

	templateFile = "email_template.html"
	logoFile     = "logo.svg"
)

type SMTPConfig struct {
	Host string `json:"smtp_host"`
	Port string `json:"smtp_port"`
	User string `json:"smtp_user"`
	Pass string `json:"smtp_pass"`
	From string `json:"smtp_from"`
}
