package settlementapi

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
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
	return c.runTx(ctx,
		"payment", "update-payment-record",
		paymentID,
		req.Sender,
		req.Receiver,
		strconv.FormatUint(req.Amount, 10),
		req.Currency,
		status,
		req.MetadataHash,
		strconv.FormatUint(req.CreatedAt, 10),
		strconv.FormatUint(settledAt, 10),
	)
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
