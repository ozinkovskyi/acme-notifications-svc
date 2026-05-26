# acme-notifications-svc

Email + SMS dispatch for the Acme Workflow platform. Async via in-memory queue (production swaps to SQS). Stateless workers; templates loaded at boot.

## Architecture

```
acme-workflows-engine ──Queue──► acme-notifications-svc ──HTTP──► SendGrid (email)
acme-billing-svc      ──Queue──►                        ──HTTP──► Twilio (SMS)
```

Leaf service — calls outbound providers, doesn't depend on any internal service.

## Quickstart

```bash
go run ./cmd/worker
```

Required env:
- `SENDGRID_API_KEY`
- `TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN`
- `QUEUE_URL` (SQS) — local dev uses an in-process channel

## Docs

- [Template syntax](./docs/template-syntax.md) — handlebars-like, variable injection
- [Retry policy](./docs/retry-policy.md) — exponential backoff + dead-letter
- [Runbook](./docs/runbook.md) — common incidents, provider escalation

Full platform docs: [acme-docs](https://github.com/ozinkovskyi/acme-docs)
