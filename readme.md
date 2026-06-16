# FinSettle Chain

**A Cosmos SDK based tokenized deposit settlement prototype for regulated financial institutions.**

FinSettle models how banks and institutional participants can use blockchain rails for permissioned tokenized deposits, liquidity locking, maker-checker approval, final settlement, audit indexing, and reconciliation reporting.

This is not a generic payment demo. It is designed around the controls banks care about: participant permissioning, KYC state, locked liquidity, idempotent payment instructions, settlement finality, operational auditability, and reconciliation evidence.

## What FinSettle Demonstrates

- Permissioned bank/fintech participant onboarding
- KYC, risk tier, and frozen account controls
- Tokenized deposit balances with `available` and `locked` liquidity
- Payment lifecycle: `CREATED -> APPROVED -> SETTLED`
- Maker-checker separation for payment approval and settlement
- API-level RBAC for banking operations
- ABCI++ proposal validation for malformed payment transactions
- CometBFT/Cosmos SDK event indexing for audit and reconciliation
- Operations dashboard with live blocks, payment inspection, liquidity reconciliation, finality reporting, and JSON/CSV exports
- GKE-oriented production architecture direction

## Screenshots

### Operations Overview

![Operations Overview](docs/assets/Overview.png)

### Liquidity Reconciliation And Finality

![Liquidity Reconciliation And Finality](docs/assets/Reconciliation.png)

### Payment Lifecycle Inspection

![Payment Lifecycle Inspection](docs/assets/Payments-inspection-1.png)

### Audit Event Trail

![Audit Event Trail](docs/assets/Audit-Events.png)

### Payment Operations

![Payment Operations](docs/assets/Payments-1.png)

### Additional Dashboard Views

| Participants | Compliance |
| --- | --- |
| ![Participants](docs/assets/Participants.png) | ![Compliance](docs/assets/Compliance.png) |

| Deposits | Payment Inspector Detail |
| --- | --- |
| ![Deposits](docs/assets/Deposits.png) | ![Payment Inspector Detail](docs/assets/Payments-inspection-2.png) |

| Payment Operations Detail |
| --- |
| ![Payment Operations Detail](docs/assets/Payments-2.png) |

## Why This Matters For Banks

Banks exploring tokenized deposits need more than a smart contract. They need an operating model that answers:

- Who is allowed to participate?
- Is the sender/receiver compliant?
- Is liquidity available before the payment is accepted?
- Is money locked before approval?
- Who created, approved, and settled the instruction?
- Is final settlement visible at block height/tx index level?
- Can operations and audit teams reconcile balances and events?

FinSettle implements those concepts end to end in a compact, inspectable prototype.

## System Overview

```mermaid
flowchart LR
    BankOps["Bank Operations / Partner System"] --> API["Settlement API<br/>Go HTTP service"]
    Dashboard["Operations Dashboard<br/>localhost:8090"] --> API
    Dashboard --> AuditAPI["Audit API<br/>Event Indexer"]

    API --> Chain["FinSettle Chain<br/>Cosmos SDK + CometBFT"]

    Chain --> Participant["x/participant<br/>Institution Registry"]
    Chain --> Compliance["x/compliance<br/>KYC / Risk / Freeze"]
    Chain --> Deposit["x/deposit<br/>Available + Locked Balances"]
    Chain --> Payment["x/payment<br/>Instruction Lifecycle"]
    Chain --> ABCI["ABCI++ Proposal Validation"]

    Chain --> Events["On-chain Events"]
    Events --> Indexer["Event Indexer<br/>Go Poller"]
    Indexer --> AuditAPI
```

## On-chain Module Architecture

```mermaid
flowchart TB
    Msgs["Transactions"] --> PaymentMsg["Create / Approve / Settle Payment"]
    Msgs --> ParticipantMsg["Register Participant"]
    Msgs --> ComplianceMsg["Create Compliance Account"]
    Msgs --> DepositMsg["Issue Deposit"]

    PaymentMsg --> PaymentKeeper["x/payment Keeper"]
    ParticipantMsg --> ParticipantKeeper["x/participant Keeper"]
    ComplianceMsg --> ComplianceKeeper["x/compliance Keeper"]
    DepositMsg --> DepositKeeper["x/deposit Keeper"]

    PaymentKeeper --> ParticipantCheck["Participant Active?<br/>Currency Allowed?"]
    PaymentKeeper --> ComplianceCheck["KYC Approved?<br/>Not Frozen?"]
    PaymentKeeper --> DepositLock["Lock / Settle Deposit"]
    PaymentKeeper --> MakerChecker["Maker-checker Validation"]
    PaymentKeeper --> Idempotency["Idempotency Key Check"]

    ParticipantCheck --> ParticipantKeeper
    ComplianceCheck --> ComplianceKeeper
    DepositLock --> DepositKeeper

    ParticipantKeeper --> State["Cosmos SDK State"]
    ComplianceKeeper --> State
    DepositKeeper --> State
    PaymentKeeper --> State
```

## Payment And Liquidity Flow

```mermaid
sequenceDiagram
    participant BankA as Bank A / Sender
    participant API as Settlement API
    participant P as x/participant
    participant C as x/compliance
    participant D as x/deposit
    participant Pay as x/payment
    participant I as Event Indexer
    participant Dash as Dashboard

    BankA->>API: Register participants
    API->>P: MsgCreateParticipantRecord
    BankA->>API: Create compliance accounts
    API->>C: MsgCreateComplianceAccount
    BankA->>API: Issue tokenized deposit
    API->>D: MsgCreateDepositBalance
    BankA->>API: Create payment instruction
    API->>Pay: MsgCreatePaymentRecord
    Pay->>P: Validate active participants and currency
    Pay->>C: Validate KYC and freeze state
    Pay->>D: Lock sender liquidity
    Pay-->>I: payment_created + deposit_locked
    BankA->>API: Checker approves payment
    API->>Pay: MsgUpdatePaymentRecord APPROVED
    BankA->>API: Treasury settles payment
    API->>Pay: MsgUpdatePaymentRecord SETTLED
    Pay->>D: Move locked funds to receiver
    Pay-->>I: payment_updated + deposit_settled
    I-->>Dash: Indexed audit and reconciliation data
```

## Payment Lifecycle

```mermaid
stateDiagram-v2
    [*] --> CREATED: maker creates instruction
    CREATED --> APPROVED: checker approves
    CREATED --> CANCELLED: cancelled
    CREATED --> REJECTED: rejected
    APPROVED --> SETTLED: treasury settles
    APPROVED --> CANCELLED: cancelled
    APPROVED --> REJECTED: rejected
    SETTLED --> [*]
    CANCELLED --> [*]
    REJECTED --> [*]
```

## Reconciliation Model

```mermaid
flowchart LR
    Events["Indexed Chain Events"] --> Recon["Reconciliation Engine<br/>Dashboard"]

    Events --> Issued["deposit_issued<br/>Issued Volume"]
    Events --> Locked["deposit_locked<br/>Reserved Liquidity"]
    Events --> Settled["deposit_settled<br/>Final Movement"]
    Events --> PaymentCreated["payment_created<br/>Instruction Evidence"]
    Events --> PaymentUpdated["payment_updated<br/>Approval / Settlement Evidence"]

    Recon --> Liquidity["Currency Liquidity<br/>Available / Locked / Total"]
    Recon --> Balances["Balance Movement<br/>Issued / In / Out / Closing"]
    Recon --> Finality["Payment Finality<br/>Block Height + Tx Index"]
    Recon --> Export["JSON / CSV Export"]
```

## Controls Matrix

| Control | Where It Is Enforced | Purpose |
| --- | --- | --- |
| Participant registry | `x/participant` | Only onboarded institutions can participate |
| Currency permission | `x/participant` + `x/payment` | Participants can transact only in allowed currencies |
| KYC approval | `x/compliance` + `x/payment` | Sender and receiver must be approved |
| Frozen account block | `x/compliance` + `x/payment` | Frozen accounts cannot settle |
| Liquidity lock | `x/deposit` + `x/payment` | Sender funds are locked when payment is created |
| Maker-checker | API + `x/payment` | Creator cannot approve or settle own payment |
| Idempotency key | `x/payment` | Duplicate payment instructions are rejected |
| Finality evidence | Event indexer + dashboard | Block height/tx index visible for audit |
| Reconciliation export | Dashboard | Audit/review teams can export JSON/CSV evidence |

## Dashboard Capabilities

- **Overview**: live indexed height, event count, payment status, recent activity, live block stream
- **Participants**: onboard regulated participants with role, status, jurisdiction, and allowed currencies
- **Deposits**: issue tokenized deposits and monitor available/locked liquidity
- **Payments**: create, approve, settle, and inspect payment lifecycle
- **Reconciliation**: liquidity totals, balance movements, finality reporting, JSON/CSV export
- **Compliance**: manage KYC, risk, and frozen account state
- **Audit Events**: searchable event trail from CometBFT block results

## Local Architecture

```mermaid
flowchart LR
    Browser["Browser<br/>localhost:8090"] --> Dashboard["Dashboard Service<br/>Go embedded UI"]
    Dashboard --> SettlementAPI["Settlement API<br/>localhost:8080"]
    Dashboard --> EventIndexer["Event Indexer<br/>localhost:8081"]

    SettlementAPI --> CLI["finsettle-chaind CLI"]
    CLI --> Node["Local CometBFT Node<br/>localhost:26657"]
    EventIndexer --> Node
    Node --> App["Cosmos SDK App"]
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
node --check cmd/dashboard/static/app.js
ignite chain build --yes
```

## Run Locally

Open each command in a separate terminal from the project root:

```bash
cd finsettle-chain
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

## Five-minute Demo Flow

Use the dashboard.

1. Go to **Participants**.
2. Register Alice:
   - participant ID: `BANK-ALICE`
   - legal name: `Bank Alice`
   - address: `$ALICE`
   - role: `BANK`
   - status: `ACTIVE`
   - allowed currencies: `USD,EUR`
   - jurisdiction: `US`
3. Register Bob:
   - participant ID: `BANK-BOB`
   - legal name: `Bank Bob`
   - address: `$BOB`
   - role: `BANK`
   - status: `ACTIVE`
   - allowed currencies: `USD,EUR`
   - jurisdiction: `US`
4. Go to **Compliance** and create approved compliance accounts for Alice and Bob:
   - KYC: `APPROVED`
   - risk: `LOW`
   - frozen: `false`
5. Go to **Deposits** and issue tokenized USD deposit to Alice:
   - owner: `$ALICE`
   - amount: `1000`
   - currency: `USD`
6. Go to **Payments** and create:
   - payment ID: `PAY-DEMO-001`
   - sender: `$ALICE`
   - receiver: `$BOB`
   - amount: `100`
   - currency: `USD`
   - metadata hash: `invoice-demo-hash`
   - instruction ID: `INST-PAY-DEMO-001`
   - end-to-end ID: `E2E-PAY-DEMO-001`
   - client ref: `CLIENT-PAY-DEMO-001`
   - idempotency key: `IDEMP-PAY-DEMO-001`
   - debtor agent: `BANKUS33`
   - creditor agent: `BANKGB22`
   - settlement rail: `FINSETTLE`
7. Verify Alice liquidity moves from `available` to `locked`.
8. Approve the payment.
9. Settle the payment.
10. Click **Inspect** on the payment row.
11. Verify maker, checker, settler, lifecycle events, and finality.
12. Go to **Reconciliation**.
13. Verify issued deposits, locked liquidity, settled volume, balance movement, and finality table.
14. Export JSON or CSV reconciliation evidence.
15. Go to **Audit Events** and verify the complete event trail.

## Demo RBAC Principals

The dashboard sends demo RBAC principals automatically.

| Action | Role |
| --- | --- |
| Register participant | `OPERATOR` |
| Create compliance account | `COMPLIANCE_OFFICER` |
| Issue tokenized deposit | `TREASURY` |
| Create payment | `SETTLEMENT_MAKER` |
| Approve payment | `SETTLEMENT_CHECKER` |
| Settle payment | `TREASURY` |

The chain also enforces maker-checker: the `createdBy` user cannot be the same as `approvedBy` or `settledBy`.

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

## Production Deployment Direction

The intended production deployment target is **GKE Standard**.

```mermaid
flowchart TB
    Users["Bank Users / Partner Apps"] --> Ingress["HTTPS Ingress / Load Balancer"]
    Ingress --> DashboardSvc["Dashboard Service"]
    Ingress --> APISvc["Settlement API Service"]

    subgraph GKE["GKE Standard Cluster"]
      DashboardSvc --> APISvc
      APISvc --> RPCSvc["Private RPC Service"]
      IndexerSvc["Event Indexer"] --> RPCSvc
      ValidatorSet["Validator StatefulSet"] --> RPCSvc
      RPCNode["Full / RPC Node StatefulSet"] --> RPCSvc
      IndexerSvc --> Postgres["Cloud SQL / Postgres"]
      DashboardSvc --> Postgres
    end

    APISvc --> KMS["Cloud KMS / Remote Signer"]
    GKE --> Monitoring["Cloud Monitoring / Logging"]
```

Production hardening areas:

- Validator and full/RPC nodes as StatefulSets
- Settlement API, event indexer, and dashboard as Deployments
- Private CometBFT RPC and gRPC
- HTTPS ingress for dashboard/API
- Cloud SQL/Postgres for indexed audit data
- Secret Manager/KMS or remote signer for key handling
- OIDC/JWT identity mapped to enterprise roles
- Network policies for internal service isolation
- Structured logs, metrics, traces, and alerting

See:

```text
docs/finsettle-architecture.md
```

## Conclusion

FinSettle is a compact prototype of a regulated tokenized deposit settlement network. It demonstrates how blockchain infrastructure can be combined with banking controls: permissioned participants, compliance checks, locked liquidity, maker-checker approval, final settlement, audit indexing, and reconciliation.
