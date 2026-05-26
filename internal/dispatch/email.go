package dispatch

import (
	"fmt"
	"os"
)

// sendEmail is the SendGrid bridge. Production POSTs to api.sendgrid.com/v3/mail/send
// with the Authorization header. Stub here so the file compiles without keys.
func sendEmail(recipient, subject, body string) error {
	apiKey := os.Getenv("SENDGRID_API_KEY")
	if apiKey == "" {
		// Local-dev no-op. Print to stdout so tests can capture.
		fmt.Printf("[dev-email] to=%s subject=%q body-preview=%q\n", recipient, subject, body[:min(80, len(body))])
		return nil
	}
	// Real impl:
	// req := buildSendGridRequest(recipient, subject, body)
	// resp, err := httpClient.Do(req)
	// if resp.StatusCode >= 400 { return fmt.Errorf("sendgrid %d", resp.StatusCode) }
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
