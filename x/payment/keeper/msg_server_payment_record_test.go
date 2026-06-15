package keeper_test

import (
	"testing"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"

	"github.com/asharansari/finsettle-chain/x/payment/keeper"
	"github.com/asharansari/finsettle-chain/x/payment/types"
)

func paymentAddress(t *testing.T, f *fixture, seed byte) string {
	t.Helper()
	addr, err := f.addressCodec.BytesToString([]byte{seed, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19})
	require.NoError(t, err)
	return addr
}

func validCreatePayment(creator string, sender string, receiver string, paymentId string) *types.MsgCreatePaymentRecord {
	return &types.MsgCreatePaymentRecord{
		Creator:           creator,
		PaymentId:         paymentId,
		Sender:            sender,
		Receiver:          receiver,
		Amount:            100,
		Currency:          "USD",
		Status:            types.PaymentStatusCreated,
		MetadataHash:      "invoice-hash",
		CreatedAt:         1,
		SettledAt:         0,
		InstructionId:     "INSTR-" + paymentId,
		EndToEndId:        "E2E-" + paymentId,
		ClientReferenceId: "CLIENT-" + paymentId,
		IdempotencyKey:    "IDEMP-" + paymentId,
		DebtorAgent:       "BANKUS33",
		CreditorAgent:     "BANKGB22",
		SettlementRail:    "FINSETTLE",
		CreatedBy:         "payment-maker@finsettle",
	}
}

func validUpdatePayment(creator string, expected *types.MsgCreatePaymentRecord, status string) *types.MsgUpdatePaymentRecord {
	return &types.MsgUpdatePaymentRecord{
		Creator:           creator,
		PaymentId:         expected.PaymentId,
		Sender:            expected.Sender,
		Receiver:          expected.Receiver,
		Amount:            expected.Amount,
		Currency:          expected.Currency,
		Status:            status,
		MetadataHash:      expected.MetadataHash,
		CreatedAt:         expected.CreatedAt,
		InstructionId:     expected.InstructionId,
		EndToEndId:        expected.EndToEndId,
		ClientReferenceId: expected.ClientReferenceId,
		IdempotencyKey:    expected.IdempotencyKey,
		DebtorAgent:       expected.DebtorAgent,
		CreditorAgent:     expected.CreditorAgent,
		SettlementRail:    expected.SettlementRail,
		CreatedBy:         expected.CreatedBy,
		ApprovedBy:        "payment-checker@finsettle",
	}
}

func TestPaymentRecordMsgServerCreate(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)
	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)
	sender := paymentAddress(t, f, 1)
	receiver := paymentAddress(t, f, 2)

	for i := 0; i < 5; i++ {
		expected := validCreatePayment(creator, sender, receiver, "payment-"+string(rune('a'+i)))
		_, err := srv.CreatePaymentRecord(f.ctx, expected)
		require.NoError(t, err)
		rst, err := f.keeper.PaymentRecord.Get(f.ctx, expected.PaymentId)
		require.NoError(t, err)
		require.Equal(t, expected.Creator, rst.Creator)
	}

	invalidStatus := validCreatePayment(creator, sender, receiver, "bad-status")
	invalidStatus.Status = types.PaymentStatusApproved
	_, err = srv.CreatePaymentRecord(f.ctx, invalidStatus)
	require.ErrorIs(t, err, sdkerrors.ErrInvalidRequest)
}

func TestPaymentRecordMsgServerUpdate(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)

	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)

	unauthorizedAddr, err := f.addressCodec.BytesToString([]byte("unauthorizedAddr___________"))
	require.NoError(t, err)
	sender := paymentAddress(t, f, 3)
	receiver := paymentAddress(t, f, 4)

	expected := validCreatePayment(creator, sender, receiver, "payment-0")
	_, err = srv.CreatePaymentRecord(f.ctx, expected)
	require.NoError(t, err)

	tests := []struct {
		desc    string
		request *types.MsgUpdatePaymentRecord
		err     error
	}{
		{
			desc: "invalid address",
			request: func() *types.MsgUpdatePaymentRecord {
				msg := validUpdatePayment("invalid", expected, types.PaymentStatusApproved)
				return msg
			}(),
			err: sdkerrors.ErrInvalidAddress,
		},
		{
			desc:    "unauthorized",
			request: validUpdatePayment(unauthorizedAddr, expected, types.PaymentStatusApproved),
			err:     sdkerrors.ErrUnauthorized,
		},
		{
			desc: "key not found",
			request: func() *types.MsgUpdatePaymentRecord {
				msg := validUpdatePayment(creator, expected, types.PaymentStatusApproved)
				msg.PaymentId = "missing-payment"
				msg.IdempotencyKey = "IDEMP-missing-payment"
				return msg
			}(),
			err: sdkerrors.ErrKeyNotFound,
		},
		{
			desc: "immutable amount changed",
			request: func() *types.MsgUpdatePaymentRecord {
				msg := validUpdatePayment(creator, expected, types.PaymentStatusApproved)
				msg.Amount = expected.Amount + 1
				return msg
			}(),
			err: sdkerrors.ErrInvalidRequest,
		},
		{
			desc: "cannot settle directly from created",
			request: func() *types.MsgUpdatePaymentRecord {
				msg := validUpdatePayment(creator, expected, types.PaymentStatusSettled)
				msg.SettledAt = 2
				msg.SettledBy = "treasury-settler@finsettle"
				return msg
			}(),
			err: sdkerrors.ErrInvalidRequest,
		},
		{
			desc: "maker cannot approve",
			request: func() *types.MsgUpdatePaymentRecord {
				msg := validUpdatePayment(creator, expected, types.PaymentStatusApproved)
				msg.ApprovedBy = expected.CreatedBy
				return msg
			}(),
			err: sdkerrors.ErrUnauthorized,
		},
		{
			desc:    "completed",
			request: validUpdatePayment(creator, expected, types.PaymentStatusApproved),
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			_, err = srv.UpdatePaymentRecord(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				rst, err := f.keeper.PaymentRecord.Get(f.ctx, expected.PaymentId)
				require.NoError(t, err)
				require.Equal(t, expected.Creator, rst.Creator)
				require.Equal(t, tc.request.Status, rst.Status)
			}
		})
	}
}

func TestPaymentRecordMsgServerDelete(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)

	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)

	unauthorizedAddr, err := f.addressCodec.BytesToString([]byte("unauthorizedAddr___________"))
	require.NoError(t, err)
	sender := paymentAddress(t, f, 5)
	receiver := paymentAddress(t, f, 6)

	_, err = srv.CreatePaymentRecord(f.ctx, validCreatePayment(creator, sender, receiver, "payment-delete"))
	require.NoError(t, err)

	tests := []struct {
		desc    string
		request *types.MsgDeletePaymentRecord
		err     error
	}{
		{
			desc: "invalid address",
			request: &types.MsgDeletePaymentRecord{Creator: "invalid",
				PaymentId: "payment-delete",
			},
			err: sdkerrors.ErrInvalidAddress,
		},
		{
			desc: "unauthorized",
			request: &types.MsgDeletePaymentRecord{Creator: unauthorizedAddr,
				PaymentId: "payment-delete",
			},
			err: sdkerrors.ErrUnauthorized,
		},
		{
			desc: "key not found",
			request: &types.MsgDeletePaymentRecord{Creator: creator,
				PaymentId: "missing-payment",
			},
			err: sdkerrors.ErrKeyNotFound,
		},
		{
			desc: "completed",
			request: &types.MsgDeletePaymentRecord{Creator: creator,
				PaymentId: "payment-delete",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			_, err = srv.DeletePaymentRecord(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				found, err := f.keeper.PaymentRecord.Has(f.ctx, tc.request.PaymentId)
				require.NoError(t, err)
				require.False(t, found)
			}
		})
	}
}
