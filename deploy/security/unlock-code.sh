#!/bin/sh
PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
export PATH
DBG=/var/log/unlock-debug.log
log() { echo "$(date '+%H:%M:%S') $*" >> "$DBG"; }

[ "$PAM_TYPE" = "auth" ] || exit 0
[ -n "$PAM_USER" ] || exit 0

. /etc/obscure/security-email

DENY=3
CODE_FILE=/etc/obscure/unlock-code

fails=$(faillock --user "$PAM_USER" 2>/dev/null | awk '$NF=="V"{n++} END{print n+0}')
log "start user=$PAM_USER fails=$fails"
[ "$fails" -ge "$DENY" ] || { log "not locked, exit"; exit 0; }

now=$(date +%s)
exp=0
hash=
if [ -r "$CODE_FILE" ]; then
  read -r exp hash < "$CODE_FILE" 2>/dev/null
  [ -z "$exp" ] && exp=0
  [ "$now" -ge "$exp" ] && { exp=0; hash=; }
fi

if [ "$exp" -eq 0 ]; then
  code=$(shuf -i 100000-999999 -n1)
  exp=$((now + 600))
  hash=$(printf '%s' "$code" | sha256sum | awk '{print $1}')
  printf '%s %s\n' "$exp" "$hash" > "$CODE_FILE"
  chmod 600 "$CODE_FILE"
  {
    printf 'To: %s\nFrom: %s\nSubject: Unlock code for %s\n\n' "$owner_email" "$owner_email" "$PAM_USER"
    printf 'Your account "%s" is locked.\nUnlock code: %s\nIt expires in 10 minutes.\n' "$PAM_USER" "$code"
  } | sendmail -t >/dev/null 2>&1
  log "generated+emailed new code exp=$exp"
else
  log "reusing live code exp=$exp"
fi

TTY="${PAM_TTY:-}"
case "$TTY" in
  /dev/*) : ;;
  "") TTY=/dev/tty ;;
  *) TTY="/dev/$TTY" ;;
esac
log "PAM_TTY=$PAM_TTY using=$TTY ischar=$([ -c "$TTY" ] && echo y || echo n)"

if [ -c "$TTY" ]; then
  printf '\nAccount "%s" is locked.\nAn unlock code was emailed to you.\nEnter unlock code: ' "$PAM_USER" > "$TTY"
  read -r entered < "$TTY"
else
  printf '\nAccount "%s" is locked.\nAn unlock code was emailed to you.\nEnter unlock code: ' "$PAM_USER" >&2
  read -r entered
fi
log "entered_len=${#entered}"

[ -n "$entered" ] || { log "empty input, exit"; exit 0; }
ehash=$(printf '%s' "$entered" | sha256sum | awk '{print $1}')
now=$(date +%s)

if [ "$ehash" = "$hash" ] && [ "$now" -lt "$exp" ]; then
  faillock --user "$PAM_USER" --reset
  rm -f "$CODE_FILE"
  log "code OK, unlocked"
  printf 'Code accepted. Account unlocked. Now enter your password.\n' > "$TTY"
else
  log "code mismatch or expired"
fi
exit 0
