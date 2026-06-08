# FinSettle Chain Architecture Notes

FinSettle Chain is a permissioned-style settlement blockchain built with Cosmos SDK, Go, CometBFT, and ABCI++. It models a banking payment network where regulated participants can create, approve, and settle payment records only after compliance checks pass.

## System Diagram

```mermaid
flowchart LR
    BankA["Bank / Partner System"] --> API["Settlement API<br/>Go HTTP service"]
    API --> CLI["Local Chain Client<br/>demo: finsettle-chaind CLI"]
    CLI --> Node["FinSettle Node"]
    Node --> ABCI["ABCI++ Proposal Handlers"]
    ABCI --> Modules["Cosmos SDK Modules"]
    Modules --> Compliance["x/compliance<br/>KYC, risk, freeze state"]
    Modules --> Payment["x/payment<br/>payment lifecycle"]
    Node --> Events["Cosmos Events"]
    Events --> Indexer["Event Indexer<br/>Go polling service"]
    Indexer --> AuditAPI["Audit API<br/>/events"]
    AuditAPI --> Dashboard["FinSettle Dashboard<br/>operations UI"]
    API --> Dashboard
```

## What Runs Where

- `x/compliance`: on-chain compliance state. It stores whether an account is KYC approved, risk tiered, or frozen.
- `x/payment`: on-chain payment lifecycle. It enforces create, approve, settle, reject, and cancel rules.
- `app/proposal_handlers.go`: ABCI++ proposal validation. It filters or rejects structurally invalid payment transactions before block execution.
- `internal/settlementapi`: off-chain Go API layer. Banks call this instead of directly using the chain CLI.
- `cmd/settlement-api`: runnable API process for local integration testing.
- `internal/eventindexer`: off-chain event indexer. It polls CometBFT RPC, extracts payment/compliance events, and persists them.
- `cmd/event-indexer`: runnable audit/reconciliation service.
- `cmd/dashboard`: embedded dashboard UI with proxy routes to the settlement API and event indexer.

## Why ABCI++ Is Used

ABCI++ lets the application influence block proposal handling before final execution.

In this project:

- `PrepareProposal` filters invalid payment transactions from the proposer block.
- `ProcessProposal` rejects a proposal if it contains malformed payment transactions.
- Stateful business rules still run inside module MsgServers during execution.

Important interview point: ABCI++ logic must be deterministic. Do not call external APIs, databases, clocks, or random generators from proposal validation.

## Payment Lifecycle

```mermaid
stateDiagram-v2
    [*] --> CREATED
    CREATED --> APPROVED
    CREATED --> CANCELLED
    CREATED --> REJECTED
    APPROVED --> SETTLED
    APPROVED --> CANCELLED
    APPROVED --> REJECTED
    SETTLED --> [*]
    CANCELLED --> [*]
    REJECTED --> [*]
```

## Local Run

Start the chain:

```bash
ignite chain serve --reset-once
```

Start the API in another terminal:

```bash
FINSETTLE_FROM=alice go run ./cmd/settlement-api
```

Health check:

```bash
curl http://localhost:8080/healthz
```

Create compliance accounts:

```bash
curl -X POST http://localhost:8080/compliance/accounts \
  -H 'Content-Type: application/json' \
  -d '{"address":"<alice_address>","kycStatus":"APPROVED","riskTier":"LOW","isFrozen":false,"updatedAt":1}'
```

Create a payment:

```bash
curl -X POST http://localhost:8080/payments \
  -H 'Content-Type: application/json' \
  -d '{"paymentId":"PAY-001","sender":"<alice_address>","receiver":"<bob_address>","amount":100,"currency":"USD","metadataHash":"invoice-hash","createdAt":1}'
```

Approve a payment:

```bash
curl -X POST http://localhost:8080/payments/PAY-001/approve \
  -H 'Content-Type: application/json' \
  -d '{"sender":"<alice_address>","receiver":"<bob_address>","amount":100,"currency":"USD","metadataHash":"invoice-hash","createdAt":1}'
```

Settle a payment:

```bash
curl -X POST http://localhost:8080/payments/PAY-001/settle \
  -H 'Content-Type: application/json' \
  -d '{"sender":"<alice_address>","receiver":"<bob_address>","amount":100,"currency":"USD","metadataHash":"invoice-hash","createdAt":1,"settledAt":2}'
```

Query a payment:

```bash
curl http://localhost:8080/payments/PAY-001
```

Start the event indexer:

```bash
FINSETTLE_RPC_URL=http://localhost:26657 go run ./cmd/event-indexer
```

Check indexer health:

```bash
curl http://localhost:8081/healthz
```

Query indexed audit events:

```bash
curl 'http://localhost:8081/events?paymentId=PAY-001'
curl 'http://localhost:8081/events?type=payment_updated'
```

Start the dashboard:

```bash
FINSETTLE_DASHBOARD_ADDR=:8090 \
FINSETTLE_INDEXER_URL=http://localhost:8081 \
FINSETTLE_SETTLEMENT_URL=http://localhost:8080 \
go run ./cmd/dashboard
```

Open:

```text
http://localhost:8090
```

## Interview Answer

"I built a Cosmos SDK based settlement chain with separate compliance and payment modules. Compliance owns KYC, risk tier, and account freeze state. Payment owns the settlement lifecycle and checks both sender and receiver compliance before allowing a transaction. I added ABCI++ proposal handlers so malformed payment transactions can be filtered or rejected before block execution, while deterministic stateful business validation remains inside module MsgServers. On top of the chain I added a Go settlement API so bank systems can integrate through REST endpoints instead of directly calling the node CLI. I also added an event indexer that polls CometBFT block results, extracts payment and compliance events, persists them, and exposes an audit API for reconciliation and reporting. Finally, I added an operations dashboard that uses the settlement API for actions and the indexer API for read-side audit views. In production I would replace the demo CLI-backed client with gRPC or Tendermint RPC signing, add proper signer custody, authN/authZ, idempotency keys, stronger persistent storage, metrics, tracing, and GCP deployment through Terraform."

## Production Upgrades

- Replace CLI transaction submission with gRPC/Tendermint RPC signing.
- Add JWT or mTLS authentication for banks and internal services.
- Add idempotency keys for payment creation.
- Store off-chain request metadata in Postgres; keep only hashes and settlement state on-chain.
- Replace JSONL indexer storage with Postgres, BigQuery, or Cloud Spanner depending on reporting needs.
- Add replay-safe indexer checkpoints and backfill jobs.
- Deploy validators, sentry nodes, API, and indexer on GCP.
- Use Cloud KMS/HSM or institutional custody for validator and transaction signing keys.
- Add OpenTelemetry metrics, structured logs, and alerting.
- Add dashboard authentication, role-based access, and read-only auditor mode.
