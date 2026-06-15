# FinSettle Chain

FinSettle Chain is a production-style blockchain settlement demo built with **Go, Cosmos SDK, CometBFT, and ABCI++**.

It models how a regulated banking payment network can handle participant onboarding, tokenized deposit issuance, compliance checks, locked liquidity, payment settlement, audit events, and operational visibility on a custom blockchain.

## What It Includes

- Cosmos SDK blockchain with custom modules
- `x/participant` module for permissioned bank/fintech participant registry
- `x/compliance` module for KYC status, risk tier, and frozen account state
- `x/deposit` module for tokenized deposit balances with available and locked funds
- `x/payment` module for bank-grade payment lifecycle: `CREATED -> APPROVED -> SETTLED`
- API-level RBAC and on-chain maker-checker controls for payment approval/settlement
- ABCI++ proposal validation for malformed payment transactions
- Settlement API for application/bank integration
- Event indexer for audit and reconciliation
- Operations dashboard for participants, deposits, compliance, payments, and audit events
- GKE-oriented production architecture notes

## Architecture

```mermaid
flowchart LR
    Dashboard["Dashboard<br/>localhost:8090"] --> SettlementAPI["Settlement API<br/>localhost:8080"]
    Dashboard --> Indexer["Event Indexer<br/>localhost:8081"]

    SettlementAPI --> Chain["FinSettle Chain<br/>Cosmos SDK"]
    Chain --> Participant["x/participant"]
    Chain --> Compliance["x/compliance"]
    Chain --> Deposit["x/deposit"]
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

1. Go to **Participants**.
2. Register Alice as participant:
   - participant ID: `BANK-ALICE`
   - legal name: `Bank Alice`
   - address: `$ALICE`
   - role: `BANK`
   - status: `ACTIVE`
   - allowed currencies: `USD,EUR`
   - jurisdiction: `US`
3. Register Bob as participant:
   - participant ID: `BANK-BOB`
   - legal name: `Bank Bob`
   - address: `$BOB`
   - role: `BANK`
   - status: `ACTIVE`
   - allowed currencies: `USD,EUR`
   - jurisdiction: `US`
4. Go to **Compliance**.
5. Create compliance account for Alice:
   - address: `$ALICE`
   - KYC: `APPROVED`
   - risk: `LOW`
   - frozen: `false`
6. Create compliance account for Bob:
   - address: `$BOB`
   - KYC: `APPROVED`
   - risk: `LOW`
   - frozen: `false`
7. Go to **Deposits**.
8. Issue tokenized deposit to Alice:
   - owner: `$ALICE`
   - amount: `1000`
   - currency: `USD`
9. Go to **Payments**.
10. Create payment:
   - payment ID: `PAY-DEMO-001`
   - sender: `$ALICE`
   - receiver: `$BOB`
   - amount: `100`
   - currency: `USD`
   - metadata hash: `invoice-demo-hash`
   - instruction ID: `INST-PAY-DEMO-001`
   - end-to-end ID: `E2E-PAY-DEMO-001`
   - idempotency key: `IDEMP-PAY-DEMO-001`
   - debtor agent: `BANKUS33`
   - creditor agent: `BANKGB22`
   - settlement rail: `FINSETTLE`
11. Verify Alice's deposit moved from available to locked.
12. Approve the payment.
13. Settle the payment.
14. Go to **Audit Events**.
15. Verify:
   - `Participant registered`
   - `Compliance account created`
   - `Deposit issued`
   - `Payment created`
   - `Funds locked`
   - `Payment moved to approved`
   - `Payment settled`
   - `Deposit settled`

The dashboard sends demo RBAC principals automatically:

| Action | Role |
| --- | --- |
| Register participant | `OPERATOR` |
| Create compliance account | `COMPLIANCE_OFFICER` |
| Issue tokenized deposit | `TREASURY` |
| Create payment | `SETTLEMENT_MAKER` |
| Approve payment | `SETTLEMENT_CHECKER` |
| Settle payment | `TREASURY` |

The chain also enforces maker-checker: the `createdBy` user cannot be the same as the `approvedBy` or `settledBy` user.

## Useful Queries

Latest chain height:

```bash
curl -s http://localhost:26657/status | jq '.result.sync_info.latest_block_height'
```

Query payment state:

```bash
finsettle-chaind query payment get-payment-record PAY-DEMO-001
```

Query participant:

```bash
finsettle-chaind query participant get-participant-record BANK-ALICE
```

Query tokenized deposit balance:

```bash
finsettle-chaind query deposit get-deposit-balance "$ALICE|USD"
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
| Settlement API | `8080` | Participant/deposit/payment/compliance write API |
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
