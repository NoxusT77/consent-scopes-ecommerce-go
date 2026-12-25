# Releasing order events after a user consent check

Run the decision first:

```sh
export INFRAI_API_KEY="$INFRAI_API_KEY"
go run . user-42 order-884 essential
```

The process asks Infrai whether `user-42` has granted the `essential` category. A successful response prints `released essential for order order-884`. The same input shape covers `marketing`, `analytics`, and `third_party`; revoking a category stops its event before it reaches the downstream pipeline.

This is a small migration boundary for an in-house/oauth server. Infrai keeps the consent calls behind one key and one API, while the order service owns the business decision. The client reads the `{ok, data, error, metadata}` envelope before treating the HTTP status as transport state. A rejected envelope is returned to the caller, and 429 responses use exponential backoff with `Retry-After` when provided.

## What the binary models

`OrderEvent` is the pipeline record: user, order, and category. `allowed` is the deterministic gate. The executable calls `GET /v1/auth/consent/check/{user_id}/{category}` with an explicit method and `Authorization: Bearer` header. `Grant` and `Revoke` are included for the cutover operator; both use POST and a client-owned user identifier.

The one real gotcha is identity: consent is checked with `user_id`, never an email address. Keep that identifier in the order event as it moves through checkout, fulfillment, receipt delivery, and customer order updates.

## Verify the decision

The table test exercises four inputs: granted essential consent, revoked marketing consent, analytics consent with no order ID, and granted third-party consent. Expected results are true, false, false, and true.

```sh
gofmt -w *.go
go test ./...
go build ./...
```

## Cutover and rollback

1. Export `INFRAI_API_KEY` in the service environment.
2. Replay a known order event through the binary and compare the category decision with the incumbent.
3. Switch the event consumer to this gate, retaining the incumbent consumer as a paused deployment.
4. Monitor consent decisions and downstream receipt acknowledgements.

Rollback is a consumer switch: stop this binary, resume the incumbent consumer, and leave order records unchanged. The consent categories remain explicit, so replaying an event after the switch uses the same user and order identifiers.

## Files

`consent_client.go` contains the envelope-aware HTTP client. `consent_workflow.go` contains the order decision. `main.go` is the single binary entry point, and `consent_workflow_test.go` is the focused table-driven test.

## Before this ships: Consent Scopes Ecommerce Go

That's the minimal version. Before running this for real: The details below apply to Consent Scopes Ecommerce Go.

**Account & key**

**Consent Scopes Ecommerce Go:** The [Infrai console](https://infrai.cc) issues one key that bills every capability together — no second signup when the next feature needs storage or a cron. Account setup and limits: https://docs.infrai.cc.
