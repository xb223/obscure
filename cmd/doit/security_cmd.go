package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/obscure-toolkit/obscure/internal/security"
)

const defaultAlertSender = "yourgmailaddress@gmail.com"

func cmdSecurity(_ []string, stdout, stderr io.Writer) int {
	if len(os.Args) < 3 {
		fmt.Fprintln(stderr, "doit: security requires a subcommand: setup, test-email, or status")
		return 2
	}

	subcommand := os.Args[2]

	switch subcommand {
	case "setup":
		return securitySetup(stdout, stderr)
	case "test-email":
		return securityTestEmail(stdout, stderr)
	case "status":
		return securityStatus(stdout, stderr)
	default:
		fmt.Fprintf(stderr, "doit: unknown security command %q\n", subcommand)
		return 2
	}
}

func securitySetup(stdout, stderr io.Writer) int {
	if os.Geteuid() != 0 {
		fmt.Fprintln(stderr, "doit: security setup requires root (try: sudo doit security setup)")
		return 1
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Fprint(stdout, "Enter the email address that will receive security alerts: ")
	email, err := reader.ReadString('\n')
	if err != nil {
		fmt.Fprintln(stderr, "doit:", err)
		return 1
	}
	email = strings.TrimSpace(email)

	if email == "" || !strings.Contains(email, "@") {
		fmt.Fprintln(stderr, "doit: enter a valid email address")
		return 2
	}

	code, err := security.GenerateOTP()
	if err != nil {
		fmt.Fprintln(stderr, "doit:", err)
		return 1
	}

	sender := security.EmailSender{From: defaultAlertSender, To: email}
	body := fmt.Sprintf("Your Debian security-alert verification code is:\n\n%s\n\nIf you did not request this, ignore this message.", code)

	if err := sender.Send("Verify Debian security alerts", body); err != nil {
		fmt.Fprintln(stderr, "doit:", err)
		return 1
	}

	fmt.Fprintln(stdout, "Verification code sent to", email)
	fmt.Fprint(stdout, "Enter the 6-digit code: ")

	entered, err := reader.ReadString('\n')
	if err != nil {
		fmt.Fprintln(stderr, "doit:", err)
		return 1
	}
	entered = strings.TrimSpace(entered)

	if entered != code {
		fmt.Fprintln(stderr, "doit: invalid verification code")
		return 1
	}

	if err := security.SaveOwnerEmail(email); err != nil {
		fmt.Fprintln(stderr, "doit:", err)
		return 1
	}

	fmt.Fprintln(stdout, "ok: security alerts configured for", email)
	return 0
}

func securityTestEmail(stdout, stderr io.Writer) int {
	if os.Geteuid() != 0 {
		fmt.Fprintln(stderr, "doit: security test-email requires root (try: sudo doit security test-email)")
		return 1
	}

	email, err := security.LoadOwnerEmail()
	if err != nil {
		fmt.Fprintln(stderr, "doit:", err)
		return 1
	}

	sender := security.EmailSender{From: defaultAlertSender, To: email}
	if err := sender.Send("Debian security alert test", "This is a test message from your Debian security-alert system."); err != nil {
		fmt.Fprintln(stderr, "doit:", err)
		return 1
	}

	fmt.Fprintln(stdout, "ok: test email sent to", email)
	return 0
}

func securityStatus(stdout, stderr io.Writer) int {
	email, err := security.LoadOwnerEmail()
	if err != nil {
		fmt.Fprintln(stderr, "doit:", err)
		return 1
	}

	fmt.Fprintln(stdout, "Security alert email:", email)
	return 0
}
