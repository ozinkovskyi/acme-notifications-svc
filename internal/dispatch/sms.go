package dispatch

import (
	"fmt"
	"os"
)

// sendSMS is the Twilio bridge. Production POSTs to api.twilio.com with
// basic-auth (AccountSid:AuthToken). Stub here so the file compiles
// without credentials.
func sendSMS(recipient, body string) error {
	sid := os.Getenv("TWILIO_ACCOUNT_SID")
	if sid == "" {
		fmt.Printf("[dev-sms] to=%s body-preview=%q\n", recipient, body[:min(80, len(body))])
		return nil
	}
	// Real impl:
	// req := buildTwilioRequest(sid, recipient, body)
	// resp, err := httpClient.Do(req)
	// if resp.StatusCode >= 400 { return fmt.Errorf("twilio %d", resp.StatusCode) }
	return nil
}
