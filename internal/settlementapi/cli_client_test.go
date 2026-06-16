package settlementapi

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParsePaymentForUpdateSupportsSnakeCaseQueryOutput(t *testing.T) {
	raw := []byte(`{
		"payment_record": {
			"sender": "fin1sender",
			"receiver": "fin1receiver",
			"amount": "100",
			"currency": "USD",
			"metadata_hash": "invoice-hash",
			"created_at": "10",
			"instruction_id": "INST-001",
			"end_to_end_id": "E2E-001",
			"client_reference_id": "CLIENT-001",
			"idempotency_key": "IDEMP-001",
			"debtor_agent": "BANKUS33",
			"creditor_agent": "BANKGB22",
			"settlement_rail": "FINSETTLE",
			"created_by": "payment-maker@finsettle",
			"approved_by": "payment-checker@finsettle"
		}
	}`)

	req, err := parsePaymentForUpdate(raw)

	require.NoError(t, err)
	require.Equal(t, "fin1sender", req.Sender)
	require.Equal(t, uint64(100), req.Amount)
	require.Equal(t, uint64(10), req.CreatedAt)
	require.Equal(t, "INST-001", req.InstructionID)
	require.Equal(t, "IDEMP-001", req.IdempotencyKey)
	require.Equal(t, "payment-maker@finsettle", req.CreatedBy)
	require.Equal(t, "payment-checker@finsettle", req.ApprovedBy)
}

func TestParsePaymentForUpdateSupportsCamelCaseQueryOutput(t *testing.T) {
	raw := []byte(`{
		"paymentRecord": {
			"sender": "fin1sender",
			"receiver": "fin1receiver",
			"amount": 100,
			"currency": "USD",
			"metadataHash": "invoice-hash",
			"createdAt": 10,
			"instructionId": "INST-001",
			"endToEndId": "E2E-001",
			"clientReferenceId": "CLIENT-001",
			"idempotencyKey": "IDEMP-001",
			"debtorAgent": "BANKUS33",
			"creditorAgent": "BANKGB22",
			"settlementRail": "FINSETTLE",
			"createdBy": "payment-maker@finsettle",
			"settledBy": "treasury-settler@finsettle"
		}
	}`)

	req, err := parsePaymentForUpdate(raw)

	require.NoError(t, err)
	require.Equal(t, "fin1receiver", req.Receiver)
	require.Equal(t, uint64(100), req.Amount)
	require.Equal(t, "E2E-001", req.EndToEndID)
	require.Equal(t, "FINSETTLE", req.SettlementRail)
	require.Equal(t, "treasury-settler@finsettle", req.SettledBy)
}

func TestParseChainTxResponseSupportsBroadcastOutput(t *testing.T) {
	raw := []byte(`{"height":"0","txhash":"ABC123","code":0,"raw_log":"","logs":[]}`)

	tx, err := parseChainTxResponse(raw)

	require.NoError(t, err)
	require.Equal(t, "ABC123", tx.TxHash)
	require.Equal(t, "0", tx.Height)
	require.Equal(t, uint32(0), tx.Code)
}

func TestParseChainTxResponseSupportsCommittedOutput(t *testing.T) {
	raw := []byte(`{"tx_response":{"height":"42","txhash":"ABC123","code":5,"raw_log":"duplicate idempotency key"}}`)

	tx, err := parseChainTxResponse(raw)

	require.NoError(t, err)
	require.Equal(t, "ABC123", tx.TxHash)
	require.Equal(t, "42", tx.Height)
	require.Equal(t, uint32(5), tx.Code)
	require.Equal(t, "duplicate idempotency key", txLog(tx))
}
