# Notifications runbook

## Common incidents

### Email delivery rate dropped

**Symptom**: SendGrid dashboard shows our delivery rate dropping below 95%.

**Response**:
1. Check the categories in SendGrid → Bounce / Block / Spam Report tabs.
2. If bounces are concentrated on one domain (e.g. yahoo.com), it's likely a reputation issue — check our IP's reputation at sender-score.org.
3. If spam reports are up, audit recent template changes for misleading subject lines.
4. If blocks are widespread, escalate to SendGrid support — usually a provider-side IP allowlist issue.

### SMS opt-out compliance

If a user replies STOP to one of our SMS messages, Twilio automatically blocks further messages to that number. We don't see those failures as our errors — they show up as Twilio 21610 errors.

**Important**: never bypass opt-out via Twilio's API. Carriers' compliance auditors check this.

### DLQ growing

**Symptom**: paged at 100 messages in DLQ.

**Response**:
1. Run `./acme-notif dlq-summary` — groups by error class.
2. Most common: bad recipient addresses (mistyped emails). Notify the publisher service so they can clean up.
3. If errors are spread across many recipients with the same error code, it's likely a credential issue (SENDGRID_API_KEY expired). Rotate.

## Provider escalation contacts

- **SendGrid**: enterprise support ticket OR support@sendgrid.com (slower).
- **Twilio**: support.twilio.com (we have a paid plan with 4h response SLA).

Internal escalation: PagerDuty → notifications-on-call → engineering lead.

## SLO

- 99% of high-priority notifications dispatched within 60s of queueing (p99).
- 99.5% of email deliveries succeed (provider-side).
- DLQ size < 100 messages 99% of the time.
