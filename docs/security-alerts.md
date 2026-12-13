# SSH security email alerts

This feature sends an email alert when someone successfully logs in to the
Debian host over SSH. It also includes an example `fail2ban` configuration that
bans an IP address after three failed SSH attempts within ten minutes.

## Install dependencies

```bash
sudo apt update
sudo apt install msmtp msmtp-mta fail2ban
```

## Configure outgoing email

Create `/etc/msmtprc`:

```ini
defaults
auth           on
tls            on
tls_trust_file /etc/ssl/certs/ca-certificates.crt
logfile        /var/log/msmtp.log

account        gmail
host           smtp.gmail.com
port           587
from           yourgmailaddress@gmail.com
user           yourgmailaddress@gmail.com
passwordeval   "echo 'YOUR_GMAIL_APP_PASSWORD'"

account default : gmail
```

Use a Gmail App Password, not your normal Gmail password. Protect the file:

```bash
sudo chmod 600 /etc/msmtprc
sudo chown root:root /etc/msmtprc
```

## Configure alerts

```bash
sudo doit security setup
sudo doit security test-email
sudo doit security status
```

`doit security setup` asks for the email address that should receive alerts,
sends a six-digit verification code, and saves the address only after the code
is entered correctly.

## Enable successful-login alerts

Install the PAM notification script:

```bash
sudo install -m 700 deploy/security/pam-ssh-login-notify.sh \
  /usr/local/bin/ssh-login-notify.sh
```

Edit the sender address in the installed script:

```bash
sudo nano /usr/local/bin/ssh-login-notify.sh
```

Replace:

```sh
SENDER="yourgmailaddress@gmail.com"
```

with your actual Gmail address.

Add this line to the end of `/etc/pam.d/sshd`:

```text
session optional pam_exec.so seteuid /usr/local/bin/ssh-login-notify.sh
```

## Enable failed-login lockout

Copy the example fail2ban configuration:

```bash
sudo cp deploy/security/fail2ban-jail.local.example /etc/fail2ban/jail.local
sudo nano /etc/fail2ban/jail.local
```

Replace both email addresses, then start fail2ban:

```bash
sudo systemctl enable --now fail2ban
sudo systemctl restart fail2ban
```

After three failed SSH attempts within ten minutes, fail2ban blocks the source
IP for one hour and sends an email alert.

## Security notes

- Use an App Password, not your normal email password.
- Keep `/etc/msmtprc` readable only by root.
- Do not lock the Debian user account after failed attempts; lock the source IP.
- Keep physical console access available in case networking or email fails.
- OTP-based unlocking is planned as a follow-up feature after email delivery is
  verified.
