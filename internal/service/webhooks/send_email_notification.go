package webhooks

import (
	"context"
	"crypto/tls"
	"database/sql"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"

	"pgvault/internal/database/dbgen"
)

func (s *Service) EncryptionKey() string { return s.env.PGVAULT_ENCRYPTION_KEY }

func (s *Service) SendEmailNotification(ctx context.Context, notification dbgen.Webhook) error {
	cfg, err := s.dbgen.WebhooksServiceGetSMTPConfig(ctx, dbgen.WebhooksServiceGetSMTPConfigParams{
		WebhookID: notification.ID, EncryptionKey: s.env.PGVAULT_ENCRYPTION_KEY,
	})
	if err != nil {
		return err
	}
	if !cfg.SmtpHost.Valid || !cfg.SmtpPort.Valid || !cfg.SmtpFrom.Valid || !cfg.SmtpTo.Valid {
		return fmt.Errorf("incomplete SMTP configuration")
	}
	host := cfg.SmtpHost.String
	address := net.JoinHostPort(host, fmt.Sprintf("%d", cfg.SmtpPort.Int32))
	recipients := splitRecipients(cfg.SmtpTo.String)
	if len(recipients) == 0 {
		return fmt.Errorf("at least one recipient is required")
	}
	subject := fmt.Sprintf("[PgVault] %s: %s", eventName(notification.EventType), notification.Name)
	message := []byte("From: " + cfg.SmtpFrom.String + "\r\nTo: " + strings.Join(recipients, ", ") + "\r\nSubject: " + subject + "\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nPgVault notification\r\n\r\nEvent: " + eventName(notification.EventType) + "\r\nNotification: " + notification.Name + "\r\nTime: " + time.Now().Format(time.RFC3339) + "\r\n")
	var auth smtp.Auth
	if cfg.SmtpUsername.Valid && cfg.SmtpUsername.String != "" {
		auth = smtp.PlainAuth("", cfg.SmtpUsername.String, cfg.SmtpPassword, host)
	}
	mode := "starttls"
	if cfg.SmtpTlsMode.Valid {
		mode = cfg.SmtpTlsMode.String
	}
	if mode == "tls" {
		return sendSMTPOverTLS(address, host, auth, cfg.SmtpFrom.String, recipients, message)
	}
	client, err := smtp.Dial(address)
	if err != nil {
		return err
	}
	defer client.Close()
	if mode == "starttls" {
		if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	return sendSMTPMessage(client, auth, cfg.SmtpFrom.String, recipients, message)
}

func sendSMTPOverTLS(address, host string, auth smtp.Auth, from string, recipients []string, message []byte) error {
	conn, err := tls.Dial("tcp", address, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	if err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer client.Close()
	return sendSMTPMessage(client, auth, from, recipients, message)
}

func sendSMTPMessage(client *smtp.Client, auth smtp.Auth, from string, recipients []string, message []byte) error {
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	for _, recipient := range recipients {
		if err := client.Rcpt(recipient); err != nil {
			return err
		}
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err = writer.Write(message); err != nil {
		return err
	}
	return writer.Close()
}

func splitRecipients(value string) []string {
	fields := strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ';' })
	out := make([]string, 0, len(fields))
	for _, field := range fields {
		if v := strings.TrimSpace(field); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func eventName(key string) string {
	if value, ok := FullEventTypes[key]; ok {
		return value
	}
	return key
}

var _ = sql.NullString{}
