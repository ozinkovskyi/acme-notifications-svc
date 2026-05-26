# Retry policy

## Exponential backoff

Failed dispatches retry with `2^attempt` second delay:

| Attempt | Delay |
|---|---|
| 1 | 2s |
| 2 | 4s |
| 3 | 8s |
| 4 | 16s |
| 5 | 32s |
| 6 | dead-letter |

After attempt 5, the message moves to the dead-letter queue. Total wall-clock from first attempt to dead-letter: ~62s.

## What counts as a retryable failure

| Failure | Retry? | Reason |
|---|---|---|
| Provider 5xx (SendGrid, Twilio) | YES | transient infra |
| Provider 429 (rate limit) | YES | back off + retry |
| Provider 401 (bad credentials) | NO → dead-letter | config error, retrying won't help |
| Provider 400 (malformed payload) | NO → dead-letter | logic bug, retrying won't help |
| Network timeout | YES | transient |
| Template not found | NO → dead-letter | logic bug |

## Dead-letter handling

Messages in the DLQ are paged to oncall after 100 accumulate or after 24h since the oldest entry, whichever comes first. To replay:

1. Inspect the dead-letter via `kubectl exec ... -- ./acme-notif dlq-list`.
2. Identify root cause (was it a provider outage? bad template? typo in recipient?).
3. Fix the root cause.
4. Replay: `./acme-notif dlq-replay --filter=<expr>`.

## Idempotency

Dispatches are NOT idempotent — re-sending the same notification twice will email the user twice. This is a deliberate trade-off: dedupe at this layer would need a Redis lookup per dispatch, and we'd rather over-deliver than under-deliver for time-sensitive notifications (2FA codes, payment confirmations).

Publishers requiring at-most-once semantics MUST do their own dedupe before publishing.

## Quiet hours

Low-priority email notifications respect a per-user quiet-hours window (default: 21:00-08:00 local). High-priority and 2FA SMS bypass this.
