package monitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/smtp"
	"strings"
	"time"
)

type NotificationConfig struct {
	SlackWebhookURL string

	SMTPHost  string
	SMTPPort  string
	SMTPUser  string
	SMTPPass  string
	EmailTo   string
	EmailFrom string
}

type MultiNotifier struct {
	http   *http.Client
	config NotificationConfig
}

func NewNotifier(cfg NotificationConfig) *MultiNotifier {
	return &MultiNotifier{
		http:   &http.Client{Timeout: 8 * time.Second},
		config: cfg,
	}
}

func (n *MultiNotifier) Notify(ctx context.Context, title string, body string) error {
	var errs []string
	if strings.TrimSpace(n.config.SlackWebhookURL) != "" {
		if err := n.sendSlack(ctx, title, body); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if n.hasSMTP() {
		if err := n.sendEmail(title, body); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func (n *MultiNotifier) sendSlack(ctx context.Context, title string, body string) error {
	payload := map[string]string{"text": "*" + title + "*\n" + body}
	b, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.config.SlackWebhookURL, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := n.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode >= 300 {
		return fmt.Errorf("slack notify failed with status %d", res.StatusCode)
	}
	return nil
}

func (n *MultiNotifier) sendEmail(title string, body string) error {
	addr := n.config.SMTPHost + ":" + n.config.SMTPPort
	auth := smtp.PlainAuth("", n.config.SMTPUser, n.config.SMTPPass, n.config.SMTPHost)
	msg := []byte("Subject: " + title + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
		body + "\r\n")
	return smtp.SendMail(addr, auth, n.config.EmailFrom, []string{n.config.EmailTo}, msg)
}

func (n *MultiNotifier) hasSMTP() bool {
	return strings.TrimSpace(n.config.SMTPHost) != "" &&
		strings.TrimSpace(n.config.SMTPPort) != "" &&
		strings.TrimSpace(n.config.SMTPUser) != "" &&
		strings.TrimSpace(n.config.SMTPPass) != "" &&
		strings.TrimSpace(n.config.EmailFrom) != "" &&
		strings.TrimSpace(n.config.EmailTo) != ""
}
