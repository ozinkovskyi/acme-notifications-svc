package templates

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// Template is one parsed message template. Body is plain text with
// handlebars-style `{{var}}` placeholders.
type Template struct {
	ID      string `json:"id"`
	Channel string `json:"channel"`
	Subject string `json:"subject,omitempty"`
	Body    string `json:"-"`
	BodyPreview string `json:"bodyPreview"`
}

// Render substitutes variables into the body. Unknown variables remain
// as literal `{{name}}` so the recipient sees the bug instead of an empty.
func (t *Template) Render(vars map[string]interface{}) (string, error) {
	out := t.Body
	for k, v := range vars {
		out = strings.ReplaceAll(out, "{{"+k+"}}", fmt.Sprintf("%v", v))
	}
	return out, nil
}

var (
	mu    sync.RWMutex
	store = map[string]Template{}
)

// LoadAll reads templates from disk. In production this comes from a
// content-management system; for now we ship a few canonical ones inline.
func LoadAll(dir string) error {
	// Hardcoded seeds — production reads YAML files from `dir`.
	seeds := []Template{
		{ID: "welcome", Channel: "email", Subject: "Welcome to Acme Workflow",
			Body: "Hi {{name}},\n\nWelcome aboard. Your account is ready: {{loginUrl}}\n\n— The Acme Team"},
		{ID: "invoice_paid", Channel: "email", Subject: "Receipt for {{invoiceNumber}}",
			Body: "Thanks for your payment of {{amount}}. View receipt: {{receiptUrl}}"},
		{ID: "payment_failed", Channel: "email", Subject: "Action required: payment failed",
			Body: "Your payment of {{amount}} failed. Update your card: {{billingUrl}}"},
		{ID: "workflow_failed", Channel: "email", Subject: "Workflow {{workflowName}} failed",
			Body: "Run {{runId}} of {{workflowName}} failed at step {{stepName}}: {{errorMessage}}"},
		{ID: "twofa_code", Channel: "sms", Body: "Your Acme verification code is {{code}}. Expires in 5 min."},
	}

	mu.Lock()
	defer mu.Unlock()
	for _, t := range seeds {
		t.BodyPreview = preview(t.Body)
		store[t.ID] = t
	}
	return nil
}

func Get(id string) (Template, bool) {
	mu.RLock()
	defer mu.RUnlock()
	t, ok := store[id]
	return t, ok
}

func ListHandler(w http.ResponseWriter, _ *http.Request) {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Template, 0, len(store))
	for _, t := range store {
		out = append(out, t)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func preview(body string) string {
	if len(body) <= 200 {
		return body
	}
	return body[:200] + "…"
}
