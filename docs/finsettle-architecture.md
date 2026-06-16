# FinSettle Chain Architecture Notes

FinSettle Chain is a permissioned-style tokenized deposit settlement blockchain built with Cosmos SDK, Go, CometBFT, and ABCI++. It models a banking network where regulated participants can issue deposit balances, lock funds for payment instructions, approve payments, and settle value only after participant and compliance checks pass.

## System Diagram

```mermaid
flowchart LR
    BankA["Bank / Partner System"] --> API["Settlement API<br/>Go HTTP service"]
    API --> CLI["Local Chain Client<br/>demo: finsettle-chaind CLI"]
    CLI --> Node["FinSettle Node"]
    Node --> ABCI["ABCI++ Proposal Handlers"]
    ABCI --> Modules["Cosmos SDK Modules"]
    Modules --> Participant["x/participant<br/>institution registry"]
    Modules --> Compliance["x/compliance<br/>KYC, risk, freeze state"]
    Modules --> Deposit["x/deposit<br/>available and locked balances"]
    Modules --> Payment["x/payment<br/>instruction lifecycle"]
    Node --> Events["Cosmos Events"]
    Events --> Indexer["Event Indexer<br/>Go polling service"]
    Indexer --> AuditAPI["Audit API<br/>/events"]
    AuditAPI --> Dashboard["FinSettle Dashboard<br/>operations UI"]
    API --> Dashboard
```

## What Runs Where

- `x/participant`: on-chain participant registry. It stores institutional identity, role, status, jurisdiction, and allowed currencies.
- `x/compliance`: on-chain compliance state. It stores whether an account is KYC approved, risk tiered, or frozen.
- `x/deposit`: on-chain tokenized deposit ledger. It tracks available and locked balances per owner/currency.
- `x/payment`: on-chain payment lifecycle. It validates participant/compliance state, locks sender funds on create, releases on cancel/reject, and transfers locked funds on settlement.
- `app/proposal_handlers.go`: ABCI++ proposal validation. It filters or rejects structurally invalid payment transactions before block execution.
- `internal/settlementapi`: off-chain Go API layer. Banks call this instead of directly using the chain CLI. It enforces demo RBAC through `X-FinSettle-User` and `X-FinSettle-Role` headers.
- `cmd/settlement-api`: runnable API process for local integration testing.
- `internal/eventindexer`: off-chain event indexer. It polls CometBFT RPC, extracts payment/compliance events, and persists them.
- `cmd/event-indexer`: runnable audit/reconciliation service.
- `cmd/dashboard`: embedded operations dashboard with proxy routes to the settlement API and event indexer. It shows indexed block progress, participant/deposit/payment state derived from audit events, payment lifecycle and maker-checker evidence, liquidity reconciliation, balance movement reporting, finality by block height/tx index, and JSON/CSV reconciliation exports.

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

## Tokenized Deposit Settlement Flow

```mermaid
sequenceDiagram
    participant BankA
    participant API as Settlement API
    participant Chain as FinSettle Chain
    participant P as x/participant
    participant C as x/compliance
    participant D as x/deposit
    participant Pay as x/payment
    participant I as Event Indexer

    BankA->>API: register participants
    API->>P: MsgCreateParticipantRecord
    BankA->>API: approve compliance accounts
    API->>C: MsgCreateComplianceAccount
    BankA->>API: issue tokenized deposit
    API->>D: MsgCreateDepositBalance
    BankA->>API: create payment instruction
    API->>Pay: MsgCreatePaymentRecord
    Pay->>P: validate active participants
    Pay->>C: validate KYC/freeze state
    Pay->>D: lock sender funds
    BankA->>API: approve and settle
    Pay->>D: move locked funds to receiver
    Chain-->>I: participant/deposit/payment events
```

## Banking Controls

- RBAC at the API boundary:
  - `OPERATOR` registers participants.
  - `COMPLIANCE_OFFICER` creates compliance accounts.
  - `TREASURY` issues deposits and settles payments.
  - `SETTLEMENT_MAKER` creates payment instructions.
  - `SETTLEMENT_CHECKER` approves payment instructions.
- Maker-checker on-chain:
  - `createdBy` is stored when a payment is created.
  - `approvedBy` must be different from `createdBy`.
  - `settledBy` must be different from `createdBy`.
  - These actors are emitted in payment audit events.

For a real bank deployment, these headers would be derived from JWT/OIDC identity and mapped to enterprise IAM groups.

## Reconciliation And Finality

The dashboard derives operational reconciliation from indexed on-chain events instead of a separate off-chain ledger:

- `deposit_issued` contributes issued tokenized deposit volume.
- `deposit_locked` shows liquidity reserved for a payment instruction.
- `deposit_settled` updates sender/receiver balance movement and settlement volume evidence.
- `payment_created` records the payment instruction and maker identity.
- `payment_updated` records approval, settlement, checker/settler identity, and finality height.

This gives a bank-style operating view: current available liquidity, current locked liquidity, settled volume, per-account movement, and payment finality by block height and transaction index. The reconciliation tab can export JSON or CSV evidence for audit/review workflows.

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
  -H 'X-FinSettle-User: compliance-officer@finsettle' \
  -H 'X-FinSettle-Role: COMPLIANCE_OFFICER' \
  -d '{"address":"<alice_address>","kycStatus":"APPROVED","riskTier":"LOW","isFrozen":false,"updatedAt":1}'
```

Register participants:

```bash
curl -X POST http://localhost:8080/participants \
  -H 'Content-Type: application/json' \
  -H 'X-FinSettle-User: platform-operator@finsettle' \
  -H 'X-FinSettle-Role: OPERATOR' \
  -d '{"participantId":"BANK-ALICE","legalName":"Bank Alice","address":"<alice_address>","role":"BANK","status":"ACTIVE","allowedCurrencies":"USD,EUR","jurisdiction":"US","createdAt":1,"updatedAt":1}'

curl -X POST http://localhost:8080/participants \
  -H 'Content-Type: application/json' \
  -H 'X-FinSettle-User: platform-operator@finsettle' \
  -H 'X-FinSettle-Role: OPERATOR' \
  -d '{"participantId":"BANK-BOB","legalName":"Bank Bob","address":"<bob_address>","role":"BANK","status":"ACTIVE","allowedCurrencies":"USD,EUR","jurisdiction":"US","createdAt":1,"updatedAt":1}'
```

Issue tokenized deposit:

```bash
curl -X POST http://localhost:8080/deposits/issue \
  -H 'Content-Type: application/json' \
  -H 'X-FinSettle-User: treasury-operator@finsettle' \
  -H 'X-FinSettle-Role: TREASURY' \
  -d '{"owner":"<alice_address>","currency":"USD","amount":1000,"updatedAt":1}'
```

Create a payment:

```bash
curl -X POST http://localhost:8080/payments \
  -H 'Content-Type: application/json' \
  -H 'X-FinSettle-User: payment-maker@finsettle' \
  -H 'X-FinSettle-Role: SETTLEMENT_MAKER' \
  -d '{"paymentId":"PAY-001","sender":"<alice_address>","receiver":"<bob_address>","amount":100,"currency":"USD","metadataHash":"invoice-hash","createdAt":1,"instructionId":"INST-PAY-001","endToEndId":"E2E-PAY-001","clientReferenceId":"CLIENT-PAY-001","idempotencyKey":"IDEMP-PAY-001","debtorAgent":"BANKUS33","creditorAgent":"BANKGB22","settlementRail":"FINSETTLE"}'
```

Approve a payment:

```bash
curl -X POST http://localhost:8080/payments/PAY-001/approve \
  -H 'Content-Type: application/json' \
  -H 'X-FinSettle-User: payment-checker@finsettle' \
  -H 'X-FinSettle-Role: SETTLEMENT_CHECKER' \
  -d '{}'
```

Settle a payment:

```bash
curl -X POST http://localhost:8080/payments/PAY-001/settle \
  -H 'Content-Type: application/json' \
  -H 'X-FinSettle-User: treasury-settler@finsettle' \
  -H 'X-FinSettle-Role: TREASURY' \
  -d '{"settledAt":2}'
```

Query a payment:

```bash
curl http://localhost:8080/payments/PAY-001
```

Query tokenized deposit balance:

```bash
curl 'http://localhost:8080/balances/<alice_address>|USD'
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
curl 'http://localhost:8081/events?type=deposit_settled'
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
