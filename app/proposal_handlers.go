package app

import (
	"fmt"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"

	paymenttypes "github.com/asharansari/finsettle-chain/x/payment/types"
)

func (app *App) installProposalHandlers() {
	defaultHandler := baseapp.NewDefaultProposalHandler(app.Mempool(), app)
	defaultPrepare := defaultHandler.PrepareProposalHandler()
	defaultProcess := defaultHandler.ProcessProposalHandler()

	app.SetPrepareProposal(func(ctx sdk.Context, req *abci.RequestPrepareProposal) (*abci.ResponsePrepareProposal, error) {
		resp, err := defaultPrepare(ctx, req)
		if err != nil {
			return nil, err
		}

		filtered := make([][]byte, 0, len(resp.Txs))
		for _, txBz := range resp.Txs {
			if err := app.validateProposalTx(txBz); err == nil {
				filtered = append(filtered, txBz)
			}
		}

		return &abci.ResponsePrepareProposal{Txs: filtered}, nil
	})

	app.SetProcessProposal(func(ctx sdk.Context, req *abci.RequestProcessProposal) (*abci.ResponseProcessProposal, error) {
		resp, err := defaultProcess(ctx, req)
		if err != nil || resp.Status == abci.ResponseProcessProposal_REJECT {
			return resp, err
		}

		for _, txBz := range req.Txs {
			if err := app.validateProposalTx(txBz); err != nil {
				app.Logger().Info("rejecting proposal with invalid payment tx", "reason", err)
				return &abci.ResponseProcessProposal{Status: abci.ResponseProcessProposal_REJECT}, nil
			}
		}

		return &abci.ResponseProcessProposal{Status: abci.ResponseProcessProposal_ACCEPT}, nil
	})
}

func (app *App) validateProposalTx(txBz []byte) error {
	tx, err := app.txConfig.TxDecoder()(txBz)
	if err != nil {
		return err
	}

	for _, msg := range tx.GetMsgs() {
		switch m := msg.(type) {
		case *paymenttypes.MsgCreatePaymentRecord:
			if err := app.validateProposalPaymentCreate(m); err != nil {
				return err
			}
		case *paymenttypes.MsgUpdatePaymentRecord:
			if err := app.validateProposalPaymentUpdate(m); err != nil {
				return err
			}
		}
	}

	return nil
}

func (app *App) validateProposalPaymentCreate(msg *paymenttypes.MsgCreatePaymentRecord) error {
	if err := app.validateProposalPaymentFields(msg.PaymentId, msg.Sender, msg.Receiver, msg.Amount, msg.Currency, msg.Status, msg.InstructionId, msg.EndToEndId, msg.IdempotencyKey, msg.DebtorAgent, msg.CreditorAgent, msg.SettlementRail, msg.CreatedBy); err != nil {
		return err
	}
	if msg.Status != paymenttypes.PaymentStatusCreated {
		return fmt.Errorf("payment create status must be %s", paymenttypes.PaymentStatusCreated)
	}
	if msg.SettledAt != 0 {
		return fmt.Errorf("new payment cannot set settledAt")
	}
	return nil
}

func (app *App) validateProposalPaymentUpdate(msg *paymenttypes.MsgUpdatePaymentRecord) error {
	if err := app.validateProposalPaymentFields(msg.PaymentId, msg.Sender, msg.Receiver, msg.Amount, msg.Currency, msg.Status, msg.InstructionId, msg.EndToEndId, msg.IdempotencyKey, msg.DebtorAgent, msg.CreditorAgent, msg.SettlementRail, msg.CreatedBy); err != nil {
		return err
	}
	if msg.Status == paymenttypes.PaymentStatusSettled && msg.SettledAt == 0 {
		return fmt.Errorf("settled payment must include settledAt")
	}
	if msg.Status != paymenttypes.PaymentStatusSettled && msg.SettledAt != 0 {
		return fmt.Errorf("only settled payment can include settledAt")
	}
	return nil
}

func (app *App) validateProposalPaymentFields(paymentID string, sender string, receiver string, amount uint64, currency string, status string, instructionID string, endToEndID string, idempotencyKey string, debtorAgent string, creditorAgent string, settlementRail string, createdBy string) error {
	if paymentID == "" {
		return fmt.Errorf("paymentId is required")
	}
	if _, err := app.AuthKeeper.AddressCodec().StringToBytes(sender); err != nil {
		return fmt.Errorf("invalid sender address: %w", err)
	}
	if _, err := app.AuthKeeper.AddressCodec().StringToBytes(receiver); err != nil {
		return fmt.Errorf("invalid receiver address: %w", err)
	}
	if amount == 0 {
		return fmt.Errorf("amount must be greater than zero")
	}
	if currency == "" {
		return fmt.Errorf("currency is required")
	}
	if !paymenttypes.IsValidPaymentStatus(status) {
		return fmt.Errorf("invalid payment status")
	}
	if instructionID == "" {
		return fmt.Errorf("instructionId is required")
	}
	if endToEndID == "" {
		return fmt.Errorf("endToEndId is required")
	}
	if idempotencyKey == "" {
		return fmt.Errorf("idempotencyKey is required")
	}
	if debtorAgent == "" || creditorAgent == "" {
		return fmt.Errorf("debtorAgent and creditorAgent are required")
	}
	if settlementRail == "" {
		return fmt.Errorf("settlementRail is required")
	}
	if createdBy == "" {
		return fmt.Errorf("createdBy is required")
	}
	return nil
}
