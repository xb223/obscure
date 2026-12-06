#!/bin/sh
# Optional: sends an email after a successful SSH login.
#
# Install as:
#   sudo install -m 700 deploy/security/pam-ssh-login-notify.sh \
#     /usr/local/bin/ssh-login-notify.sh
#
# Add this line to the end of /etc/pam.d/sshd:
#   session optional pam_exec.so seteuid /usr/local/bin/ssh-login-notify.sh

set -eu

RECIPIENT="$(awk -F= '/^owner_email=/ {print $2}' /etc/obscure/security-email)"
SENDER="yourgmailaddress@gmail.com"
HOSTNAME="$(hostname)"
USER="${PAM_USER:-unknown}"
IP="${PAM_RHOST:-unknown}"
TIME="$(date '+%Y-%m-%d %H:%M:%S %Z')"

# Do not send an alert when an SSH session closes.
if [ "${PAM_TYPE:-}" = "close_session" ]; then
    exit 0
fi

if [ -z "$RECIPIENT" ]; then
    exit 0
fi

cat <<EOF | /usr/sbin/sendmail -f "$SENDER" "$RECIPIENT"
From: Debian Security Alerts <$SENDER>
To: $RECIPIENT
Subject: Successful SSH login on $HOSTNAME
MIME-Version: 1.0
Content-Type: text/plain; charset=UTF-8

A successful SSH login occurred.

Host: $HOSTNAME
User: $USER
Source IP: $IP
Time: $TIME
EOF
