package settlementapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBinary  = "finsettle-chaind"
	defaultChainID = "finsettlechain"
	defaultFees    = "1stake"
	defaultTimeout = 20 * time.Second
)

type CLIConfig struct {
	Binary  string
	ChainID string
	From    string
	Fees    string
	Timeout time.Duration
}

type CLIChainClient struct {
	cfg CLIConfig
}

func NewCLIChainClient(cfg CLIConfig) *CLIChainClient {
	if cfg.Binary == "" {
		cfg.Binary = defaultBinary
	}
	if cfg.ChainID == "" {
		cfg.ChainID = defaultChainID
	}
	if cfg.Fees == "" {
		cfg.Fees = defaultFees
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = defaultTimeout
	}
	return &CLIChainClient{cfg: cfg}
}

func (c *CLIChainClient) RegisterParticipant(ctx context.Context, req ParticipantRequest) (TxResult, error) {
	return c.runTx(ctx,
		"participant", "create-participant-record",
		req.ParticipantID,
		req.LegalName,
		req.Address,
		req.Role,
		req.Status,
		req.AllowedCurrencies,
		req.Jurisdiction,
		strconv.FormatUint(req.CreatedAt, 10),
		strconv.FormatUint(req.UpdatedAt, 10),
	)
}

func (c *CLIChainClient) CreateComplianceAccount(ctx context.Context, req ComplianceAccountRequest) (TxResult, error) {
	return c.runTx(ctx,
		"compliance", "create-compliance-account",
		req.Address,
		req.KYCStatus,
		req.RiskTier,
		strconv.FormatBool(req.IsFrozen),
		strconv.FormatUint(req.UpdatedAt, 10),
	)
}

func (c *CLIChainClient) IssueDeposit(ctx context.Context, req DepositIssueRequest) (TxResult, error) {
	return c.runTx(ctx,
		"deposit", "create-deposit-balance",
		balanceID(req.Owner, req.Currency),
		req.Owner,
		req.Currency,
		strconv.FormatUint(req.Amount, 10),
		"0",
		strconv.FormatUint(req.UpdatedAt, 10),
	)
}

func (c *CLIChainClient) GetBalance(ctx context.Context, id string) ([]byte, error) {
	return c.run(ctx, "query", "deposit", "get-deposit-balance", id, "--output", "json")
}

func (c *CLIChainClient) CreatePayment(ctx context.Context, req CreatePaymentRequest) (TxResult, error) {
	return c.runTx(ctx,
		"payment", "create-payment-record",
		req.PaymentID,
		req.Sender,
		req.Receiver,
		strconv.FormatUint(req.Amount, 10),
		req.Currency,
		"CREATED",
		req.MetadataHash,
		strconv.FormatUint(req.CreatedAt, 10),
		"0",
		req.InstructionID,
		req.EndToEndID,
		req.ClientReferenceID,
		req.IdempotencyKey,
		req.DebtorAgent,
		req.CreditorAgent,
		req.SettlementRail,
		req.CreatedBy,
		req.ApprovedBy,
		req.SettledBy,
	)
}

func (c *CLIChainClient) ApprovePayment(ctx context.Context, paymentID string, req UpdatePaymentRequest) (TxResult, error) {
	return c.updatePayment(ctx, paymentID, req, "APPROVED", 0)
}

func (c *CLIChainClient) SettlePayment(ctx context.Context, paymentID string, req UpdatePaymentRequest) (TxResult, error) {
	return c.updatePayment(ctx, paymentID, req, "SETTLED", req.SettledAt)
}

func (c *CLIChainClient) GetPayment(ctx context.Context, paymentID string) ([]byte, error) {
	return c.run(ctx, "query", "payment", "get-payment-record", paymentID, "--output", "json")
}

func (c *CLIChainClient) updatePayment(ctx context.Context, paymentID string, req UpdatePaymentRequest, status string, settledAt uint64) (TxResult, error) {
	current, err := c.loadPaymentForUpdate(ctx, paymentID)
	if err != nil {
		return TxResult{}, err
	}
	current.SettledAt = settledAt
	if req.ApprovedBy != "" {
		current.ApprovedBy = req.ApprovedBy
	}
	if req.SettledBy != "" {
		current.SettledBy = req.SettledBy
	}

	return c.runTx(ctx,
		"payment", "update-payment-record",
		paymentID,
		current.Sender,
		current.Receiver,
		strconv.FormatUint(current.Amount, 10),
		current.Currency,
		status,
		current.MetadataHash,
		strconv.FormatUint(current.CreatedAt, 10),
		strconv.FormatUint(current.SettledAt, 10),
		current.InstructionID,
		current.EndToEndID,
		current.ClientReferenceID,
		current.IdempotencyKey,
		current.DebtorAgent,
		current.CreditorAgent,
		current.SettlementRail,
		current.CreatedBy,
		current.ApprovedBy,
		current.SettledBy,
	)
}

func (c *CLIChainClient) loadPaymentForUpdate(ctx context.Context, paymentID string) (UpdatePaymentRequest, error) {
	raw, err := c.GetPayment(ctx, paymentID)
	if err != nil {
		return UpdatePaymentRequest{}, err
	}
	return parsePaymentForUpdate(raw)
}

func parsePaymentForUpdate(raw []byte) (UpdatePaymentRequest, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()

	var root map[string]any
	if err := decoder.Decode(&root); err != nil {
		return UpdatePaymentRequest{}, err
	}

	record, ok := objectValue(root, "paymentRecord", "payment_record")
	if !ok {
		return UpdatePaymentRequest{}, errors.New("payment query response missing payment record")
	}

	amount, err := uintValue(record, "amount")
	if err != nil {
		return UpdatePaymentRequest{}, err
	}
	createdAt, err := uintValue(record, "createdAt", "created_at")
	if err != nil {
		return UpdatePaymentRequest{}, err
	}
	settledAt, _ := uintValue(record, "settledAt", "settled_at")

	return UpdatePaymentRequest{
		Sender:            stringValue(record, "sender"),
		Receiver:          stringValue(record, "receiver"),
		Amount:            amount,
		Currency:          stringValue(record, "currency"),
		MetadataHash:      stringValue(record, "metadataHash", "metadata_hash"),
		CreatedAt:         createdAt,
		SettledAt:         settledAt,
		InstructionID:     stringValue(record, "instructionId", "instruction_id"),
		EndToEndID:        stringValue(record, "endToEndId", "end_to_end_id"),
		ClientReferenceID: stringValue(record, "clientReferenceId", "client_reference_id"),
		IdempotencyKey:    stringValue(record, "idempotencyKey", "idempotency_key"),
		DebtorAgent:       stringValue(record, "debtorAgent", "debtor_agent"),
		CreditorAgent:     stringValue(record, "creditorAgent", "creditor_agent"),
		SettlementRail:    stringValue(record, "settlementRail", "settlement_rail"),
		CreatedBy:         stringValue(record, "createdBy", "created_by"),
		ApprovedBy:        stringValue(record, "approvedBy", "approved_by"),
		SettledBy:         stringValue(record, "settledBy", "settled_by"),
	}, nil
}

func objectValue(values map[string]any, keys ...string) (map[string]any, bool) {
	for _, key := range keys {
		if value, ok := values[key].(map[string]any); ok {
			return value, true
		}
	}
	return nil, false
}

func stringValue(values map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := values[key].(string); ok {
			return value
		}
	}
	return ""
}

func uintValue(values map[string]any, keys ...string) (uint64, error) {
	for _, key := range keys {
		switch value := values[key].(type) {
		case json.Number:
			return strconv.ParseUint(value.String(), 10, 64)
		case string:
			return strconv.ParseUint(value, 10, 64)
		case float64:
			return uint64(value), nil
		}
	}
	return 0, fmt.Errorf("missing numeric field %s", keys[0])
}

func balanceID(owner string, currency string) string {
	return strings.TrimSpace(owner) + "|" + strings.ToUpper(strings.TrimSpace(currency))
}

func (c *CLIChainClient) runTx(ctx context.Context, module string, command string, args ...string) (TxResult, error) {
	txArgs := append([]string{"tx", module, command}, args...)
	txArgs = append(txArgs,
		"--from", c.cfg.From,
		"--chain-id", c.cfg.ChainID,
		"--fees", c.cfg.Fees,
		"-y",
		"--output", "json",
	)

	raw, err := c.run(ctx, txArgs...)
	if err != nil {
		return TxResult{}, err
	}

	result := TxResult{Raw: string(raw)}
	var tx struct {
		TxHash string `json:"txhash"`
	}
	if err := json.Unmarshal(raw, &tx); err == nil {
		result.TxHash = tx.TxHash
	}
	return result, nil
}

func (c *CLIChainClient) run(ctx context.Context, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, c.cfg.Binary, args...)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("%s %v failed: %w: %s", c.cfg.Binary, args, err, string(out))
	}
	return out, nil
}
