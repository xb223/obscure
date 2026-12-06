package security

import (
	"fmt"
	"os/exec"
	"strings"
)

// EmailSender sends a plain-text email through the locally configured
// sendmail-compatible command. On Debian, msmtp-mta provides
// /usr/sbin/sendmail and forwards messages to the configured SMTP provider.
type EmailSender struct {
	From string
	To   string
}

// Send delivers subject and body as a simple RFC 5322 message.
func (s EmailSender) Send(subject, body string) error {
	if s.From == "" || s.To == "" {
		return fmt.Errorf("sender and recipient email addresses are required")
	}

	message := strings.Join([]string{
		"From: Debian Security Alerts <" + s.From + ">",
		"To: " + s.To,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\n")

	cmd := exec.Command("/usr/sbin/sendmail", "-f", s.From, s.To)
	cmd.Stdin = strings.NewReader(message)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("send email: %w: %s", err, strings.TrimSpace(string(output)))
	}

	return nil
}
