#!/bin/sh
[ "$PAM_TYPE" = "open_session" ] || exit 0
. /etc/obscure/security-email
HOST=$(hostname)
{
printf 'To: %s\nFrom: %s\nSubject: Successful console login on %s\n\n' "$owner_email" "$owner_email" "$HOST"
printf 'User: %s\nTerminal: %s\nTime: %s\n' "$PAM_USER" "$PAM_TTY" "$(date)"
} | sendmail -t >/dev/null 2>&1 &
exit 0
