# ESP32 LED wrapper for doit

This optional wrapper makes an ESP32-controlled LED show the result of a `doit` command:

- Yellow while `doit` is running
- Green when the command succeeds
- Red when the command fails

It assumes the ESP32 HTTP server exposes `/red`, `/yellow`, and `/green` endpoints.

## Install

1. Rename the real `doit` binary:

```sh
sudo mv /usr/local/bin/doit /usr/local/bin/doit-real
```

2. Install this wrapper as `/usr/local/bin/doit`:

```sh
sudo install -m 0755 examples/led/doit-led-wrapper.sh /usr/local/bin/doit
```

3. Test it:

```sh
sudo doit verify
```

## ESP32 address

By default, the wrapper uses:

```text
http://192.168.1.191
```

To use another ESP32 address without editing the script:

```sh
sudo DOIT_LED_URL=http://192.168.1.200 doit verify
```

Or change this line in the wrapper:

```sh
LED_URL="${DOIT_LED_URL:-http://192.168.1.191}"
```

## Safety

Do not add `-y` or another confirmation bypass to `doit-real`. The `apply` command can modify SSH, firewall, DNS, and other system settings, so its confirmation prompt is intentionally useful.

To remove the wrapper and restore the original command:

```sh
sudo mv /usr/local/bin/doit-real /usr/local/bin/doit
```
