package dispatch

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/ozinkovskyi/acme-notifications-svc/internal/queue"
	"github.com/ozinkovskyi/acme-notifications-svc/internal/templates"
)

// Dispatch routes a queued message to the right provider (SendGrid for
// email, Twilio for SMS). Failures bubble up so the caller can retry.
func Dispatch(msg queue.Message) error {
	tpl, ok := templates.Get(msg.TemplateID)
	if !ok {
		return fmt.Errorf("template %q not found", msg.TemplateID)
	}

	rendered, err := tpl.Render(msg.Variables)
	if err != nil {
		return fmt.Errorf("template render failed: %w", err)
	}

	switch msg.Channel {
	case "email":
		return sendEmail(msg.Recipient, tpl.Subject, rendered)
	case "sms":
		return sendSMS(msg.Recipient, rendered)
	default:
		return fmt.Errorf("unknown channel %q", msg.Channel)
	}
}

// SendHandler exposes the queue-publish operation over HTTP. Most traffic
// goes through SQS; this REST endpoint is for one-off ops + tests.
func SendHandler(q *queue.Queue) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Channel    string                 `json:"channel"`
			TemplateID string                 `json:"templateId"`
			Recipient  string                 `json:"recipient"`
			Variables  map[string]interface{} `json:"variables"`
			Priority   string                 `json:"priority"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}

		msg := queue.Message{
			ID:         uuid.NewString(),
			Channel:    body.Channel,
			TemplateID: body.TemplateID,
			Recipient:  body.Recipient,
			Variables:  body.Variables,
			Priority:   body.Priority,
		}
		q.Publish(msg)

		w.WriteHeader(http.StatusAccepted)
		json.NewEncoder(w).Encode(map[string]string{"notificationId": msg.ID})
	}
}
