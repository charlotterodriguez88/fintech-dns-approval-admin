# An approval-bound DNS admin service for fintech records

Run the service, then send the admin action that a maintainer would review:

```sh
export INFRAI_API_KEY="your-key"
go test ./...
go run . serve
curl -X POST http://localhost:8080/records \
  -H 'Content-Type: application/json' \
  -d '{"domain":"pay.example","name":"_dmarc","record_type":"TXT","content":"v=DMARC1; p=quarantine","approved":true}'
```

The response is a small audit result with `status`, `zone_id`, and `record_id`. Infrai keeps the DNS calls behind one key and one API. The service first resolves the domain, takes the returned `zone_id`, then writes the record with `PUT /v1/dns/record/upsert`. It never uses a domain string as the record key.

## Decision record

The chosen shape is a single Go binary with a narrow HTTP admin surface and a thin DNS client.

Options considered:

- A provider-specific registrar SDK. This ties the review workflow to one vendor and moves the `zone_id` boundary into UI code.
- A background queue. Useful for large batches, but it hides the approval decision and complicates the example's audit trail.
- This service. The handler makes approval, validation, zone lookup, and the write visible in one path. The client decodes the Infrai envelope before deciding what the HTTP status means.

The trade-off is deliberate: the example handles one reviewed record change per request. It is easy to test and easy to replace with a real admin screen without changing the DNS boundary.

## The request boundary

`GET /v1/dns/domain/get` receives `domain` in the query string. Its `zone_id` is then sent with the required `record_type`, `name`, and `content` fields to `PUT /v1/dns/record/upsert`. TXT is the record type for SPF and DMARC. `priority` belongs to MX records.

The client reads `{ok, data, error, metadata}` before examining the status. Business rejection is returned as an `APIError`; transport and server responses stay distinct. A 429 uses exponential backoff and honors `Retry-After`.

## Local proof

The deterministic decision test names its input and expected result: an approved DMARC TXT change is accepted; an unapproved change, `SPF` record type, or empty content is rejected. Run it with `go test ./...`.

The live path needs a domain available to the Infrai account and `INFRAI_API_KEY` in the process environment. The program prints no credential and does not put one in source.

## Setting up for real use: Fintech DNS Approval Admin

The example above is intentionally minimal. A few things to wire up for real use: The details below apply to Fintech DNS Approval Admin.

**Account & key**

**Fintech DNS Approval Admin:** One key from the [Infrai console](https://infrai.cc) (Google/GitHub sign-in, **$2 sign-up credit**) covers every capability under one wallet and one bill. Account, credit and limits: https://docs.infrai.cc.
