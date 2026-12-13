package security

import (
	"fmt"
	"os"
	"strings"
)

const (
	configDir  = "/etc/obscure"
	configPath = "/etc/obscure/security-email"
)

// SaveOwnerEmail stores the email address after it has been verified.
func SaveOwnerEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" || !strings.Contains(email, "@") {
		return fmt.Errorf("invalid email address")
	}

	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return fmt.Errorf("create security configuration directory: %w", err)
	}

	content := "owner_email=" + email + "\n"
	if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
		return fmt.Errorf("write security configuration: %w", err)
	}

	if err := os.Chmod(configPath, 0o600); err != nil {
		return fmt.Errorf("restrict security configuration permissions: %w", err)
	}

	return nil
}

// LoadOwnerEmail returns the verified alert recipient.
func LoadOwnerEmail() (string, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return "", fmt.Errorf("security alerts are not configured; run: sudo doit security setup")
	}

	for _, line := range strings.Split(string(data), "\n") {
		if value, ok := strings.CutPrefix(line, "owner_email="); ok {
			value = strings.TrimSpace(value)
			if value != "" {
				return value, nil
			}
		}
	}

	return "", fmt.Errorf("owner email is missing in %s", configPath)
}
