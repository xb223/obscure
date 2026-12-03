// Package led controls an ESP32-hosted status LED over HTTP.
package led

import (
	"fmt"
	"net/http"
	"time"
)

// Colors supported by the ESP32 LED endpoint.
var Colors = map[string]bool{
	"red":    true,
	"yellow": true,
	"green":  true,
	"off":    true,
}

// DefaultURL is the ESP32 address used when --led-url or DOIT_LED_URL is unset.
const DefaultURL = "http://192.168.1.191"

// Set requests one LED color. An empty URL selects DefaultURL.
func Set(baseURL, color string, timeout time.Duration) error {
	if !Colors[color] {
		return fmt.Errorf("unknown LED color %q (use red, yellow, green, or off)", color)
	}
	if baseURL == "" {
		baseURL = DefaultURL
	}

	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(baseURL + "/" + color)
	if err != nil {
		return fmt.Errorf("LED request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("LED request failed: %s", resp.Status)
	}
	return nil
}
