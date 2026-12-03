#!/bin/sh
# Wrapper that reports doit results with an ESP32-controlled LED.
# Install as /usr/local/bin/doit after renaming the real doit binary to doit-real.

LED_URL="${DOIT_LED_URL:-http://192.168.1.191}"

led() {
    curl -fsS --max-time 3 "$LED_URL/$1" >/dev/null 2>&1 || true
}

led yellow
/usr/local/bin/doit-real "$@"
status=$?

if [ "$status" -eq 0 ]; then
    led green
else
    led red
fi

exit "$status"
