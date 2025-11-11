package email

import (
	"encoding/json"
	"fmt"
	"net/smtp"
	"os"
	"strings"

	"go.uber.org/zap"

	"github.com/erickGoJi/stori-challenge/internal/domain"
)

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

// Loads SMTP configuration from environment variables or a JSON file
// Environment variables take precedence over the config file
// Input:
// log: Logger instance for logging
// path: Path to the JSON config file
// Output:
// IEmailSender: Configured email sender instance
// error: Error if loading fails
func LoadConfig(log *zap.SugaredLogger, path string) (IEmailSender, error) {
	var sc SMTPConfig
	var es EmailSender
	es.logo = logoFile
	es.template = templateFile
	es.Logger = log
	es.smtpClient = &RealSMTPClient{}
	es.authProvider = &RealAuthProvider{}
	// Check environment variable first
	if host := os.Getenv(smtpHostEnv); host != "" {
		sc.Host = host
		sc.Port = os.Getenv(smtpPortEnv)
		sc.User = os.Getenv(smtpUserEnv)
		sc.Pass = os.Getenv(smtpPassEnv)
		sc.From = os.Getenv(smtpFromEnv)
		es.SmtpConfig = &sc
		log.Infof("Loaded SMTP config from environment variables")
		return es, nil
	}

	// Fallback to config file
	file, err := os.ReadFile(path)
	if err != nil {
		log.Errorf("Failed to read SMTP config file: %v", err.Error())
		return nil, os.ErrNotExist
	}

	if err := json.Unmarshal(file, &sc); err != nil {
		log.Errorf("Failed to parse SMTP config file: %v", err.Error())
		return nil, err
	}

	log.Infof("Loaded SMTP config from file: %s", path)
	es.SmtpConfig = &sc
	return es, nil
}

// Sends an account summary email to the specified recipient
// Input:
// summary: Account summary data
// recipient: Recipient email address
// Output:
// error: Error if sending fails
func (es EmailSender) SendSummaryEmail(summary domain.AccountSummary, recipient string) error {
	body := buildEmailBody(summary)
	// Replace placeholder in template
	emailContent := strings.Replace(TemplateHTML, "{{CONTENT}}", body, 1)
	emailContent = strings.Replace(emailContent, "{{LOGO}}", LogoSVG, 1)

	subject := "Account Summary Report"
	msg := fmt.Sprintf("From: %s\nTo: %s\nSubject: %s\n\n%s", es.SmtpConfig.From, recipient, subject, emailContent)

	es.Logger.Infof("Sending email to %s via %s:%s", recipient, es.SmtpConfig.Host, es.SmtpConfig.Port)

	auth := es.authProvider.PlainAuth("", es.SmtpConfig.User, es.SmtpConfig.Pass, es.SmtpConfig.Host)
	addr := fmt.Sprintf("%s:%s", es.SmtpConfig.Host, es.SmtpConfig.Port)

	if err := es.smtpClient.SendMail(addr, auth, es.SmtpConfig.From, []string{recipient}, []byte(msg)); err != nil {
		es.Logger.Errorf("Failed to send email: %v", err.Error())
		return err
	}

	return nil
}

func buildEmailBody(summary domain.AccountSummary) string {
	var sb strings.Builder

	sb.WriteString("<h2> Account Summary Report </h2>")
	sb.WriteString(fmt.Sprintf("<p><b>Total Balance:</b> %.2f</p>", summary.TotalBalance))

	for _, m := range summary.MonthlyData {
		sb.WriteString("<hr>")
		sb.WriteString(fmt.Sprintf("<h3> Month: %s </h3>", m.MontName))
		sb.WriteString(fmt.Sprintf("<p><b>Transaction Count:</b> %d</p>", m.TransactionCount))
		sb.WriteString(fmt.Sprintf("<p><b>Average Credit:</b> %.2f</p>", m.AvgCredit))
		sb.WriteString(fmt.Sprintf("<p><b>Average Debit:</b> %.2f</p>", m.AvgDebit))
	}
	sb.WriteString("<p style='font-size:small;'> This is an automated message. </p>")

	return sb.String()
}
