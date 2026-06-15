# FinSettle Chain

FinSettle Chain is a production-style blockchain settlement demo built with **Go, Cosmos SDK, CometBFT, and ABCI++**.

It models how a regulated banking payment network can handle compliance checks, payment lifecycle management, audit events, and operational visibility on a custom blockchain.

## What It Includes

- Cosmos SDK blockchain with custom modules
- `x/compliance` module for KYC status, risk tier, and frozen account state
- `x/payment` module for payment lifecycle: `CREATED -> APPROVED -> SETTLED`
- ABCI++ proposal validation for malformed payment transactions
- Settlement API for application/bank integration
- Event indexer for audit and reconciliation
- Operations dashboard for compliance, payments, and audit events
- GKE-oriented production architecture notes

## Architecture

```mermaid
flowchart LR
    Dashboard["Dashboard<br/>localhost:8090"] --> SettlementAPI["Settlement API<br/>localhost:8080"]
    Dashboard --> Indexer["Event Indexer<br/>localhost:8081"]

    SettlementAPI --> Chain["FinSettle Chain<br/>Cosmos SDK"]
    Chain --> Compliance["x/compliance"]
    Chain --> Payment["x/payment"]
    Chain --> ABCI["ABCI++ Proposal Handlers"]

    Chain --> Events["Cosmos Events"]
    Events --> Indexer
    Indexer --> Dashboard
```

## Prerequisites

- Go
- Ignite CLI
- `jq`

Check:

```bash
go version
ignite version
jq --version
```

## Build And Test

```bash
go test ./...
ignite chain build --yes
```

## Run Locally

Open each command in a separate terminal from the project root:

```bash
cd "/Users/asharansari/Blockchain Architect/finsettle-chain"
```

### Terminal 1: Start Chain

```bash
ignite chain serve --reset-once
```

Wait until blocks are producing.

### Terminal 2: Get Demo Addresses

```bash
ALICE=$(finsettle-chaind keys show alice -a)
BOB=$(finsettle-chaind keys show bob -a)

echo "ALICE=$ALICE"
echo "BOB=$BOB"
```

Use these addresses in the dashboard forms.

### Terminal 3: Settlement API

```bash
FINSETTLE_FROM=alice \
FINSETTLE_CHAIN_ID=finsettlechain \
FINSETTLE_FEES=1stake \
go run ./cmd/settlement-api
```

Health check:

```bash
curl http://localhost:8080/healthz
```

### Terminal 4: Event Indexer

```bash
FINSETTLE_RPC_URL=http://localhost:26657 \
FINSETTLE_INDEXER_DATA=.finsettle-indexer-demo \
go run ./cmd/event-indexer
```

Health check:

```bash
curl http://localhost:8081/healthz
```

### Terminal 5: Dashboard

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

## Demo Flow

Use the dashboard:

1. Go to **Compliance**.
2. Create compliance account for Alice:
   - address: `$ALICE`
   - KYC: `APPROVED`
   - risk: `LOW`
   - frozen: `false`
3. Create compliance account for Bob:
   - address: `$BOB`
   - KYC: `APPROVED`
   - risk: `LOW`
   - frozen: `false`
4. Go to **Payments**.
5. Create payment:
   - payment ID: `PAY-DEMO-001`
   - sender: `$ALICE`
   - receiver: `$BOB`
   - amount: `1000`
   - currency: `USD`
   - metadata hash: `invoice-demo-hash`
6. Approve the payment.
7. Settle the payment.
8. Go to **Audit Events**.
9. Verify:
   - `Compliance account created`
   - `Payment created`
   - `Payment moved to approved`
   - `Payment settled`

## Useful Queries

Latest chain height:

```bash
curl -s http://localhost:26657/status | jq '.result.sync_info.latest_block_height'
```

Query payment state:

```bash
finsettle-chaind query payment get-payment-record PAY-DEMO-001
```

Query indexed events:

```bash
curl 'http://localhost:8081/events?paymentId=PAY-DEMO-001' | jq
```

Query raw block results:

```bash
curl 'http://localhost:26657/block_results?height=<HEIGHT>' | jq
```

## Fresh Demo Reset

If you restart the chain with `--reset-once`, reset the indexer data too:

```bash
rm -rf .finsettle-indexer-demo
```

Reason: `ignite chain serve --reset-once` creates a fresh chain history, but the indexer stores its last processed block height locally.

If the dashboard shows old events or stops updating, reset the indexer data and restart the indexer.

## Services

| Service | Port | Purpose |
| --- | --- | --- |
| CometBFT RPC | `26657` | Chain status, blocks, block results |
| Settlement API | `8080` | Payment/compliance write API |
| Event Indexer | `8081` | Audit event read API |
| Dashboard | `8090` | Operations UI |

## Production Direction

The intended production deployment is on **GKE Standard**:

- Validator and full/RPC node as StatefulSets
- Settlement API, event indexer, and dashboard as Deployments
- Private CometBFT RPC and gRPC
- HTTPS ingress for dashboard/API
- Cloud SQL/Postgres for indexed audit data
- Secret Manager/KMS or remote signer for key handling
- Network policies for internal service isolation

See:

```text
docs/finsettle-architecture.md
```

## Interview Summary

FinSettle Chain demonstrates end-to-end blockchain infrastructure engineering:

```text
Cosmos SDK modules + CometBFT consensus + ABCI++ validation
+ Go backend APIs + event indexing + dashboard
+ GKE-ready production architecture
```

