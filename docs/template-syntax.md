# Template syntax

Templates use a minimal handlebars-like syntax: variables are interpolated as `{{varName}}`. No conditionals, no loops, no helpers — by design. Templates are content, not logic. If you need conditional rendering, ship a different template id.

## Variable substitution

```
Hi {{name}},
Your invoice for {{amount}} is due on {{dueDate}}.
```

Variables are passed in the SQS message payload:

```json
{
  "channel": "email",
  "templateId": "invoice_due",
  "recipient": "alice@example.com",
  "variables": {
    "name": "Alice",
    "amount": "$49.00",
    "dueDate": "2026-06-15"
  }
}
```

## Unknown variables

If a template references `{{foo}}` but the payload doesn't include `foo`, the placeholder stays in the rendered output. This is intentional — broken renders should be VISIBLE to the recipient (and to monitoring) rather than silently delivering a confusing empty string.

## Authoring guidelines

- Keep email subjects under 50 chars (mobile preview truncation).
- SMS body under 140 chars (avoid multi-segment fees + Twilio's hard cap).
- All variables MUST be sanitized by the publisher before queueing — we don't HTML-escape or unicode-normalize here.
- Templates live in `internal/templates/templates.go` as seeds for now; future: load from a CMS.

## Versioning

Template ids are version-stable. To change the body, ship a new id (e.g. `invoice_due_v2`) and update the publisher to use it. Don't change a template's body in place — existing queued messages reference the old body by id.
