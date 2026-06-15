package keeper_test

import (
	"strconv"
	"testing"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"

	"github.com/asharansari/finsettle-chain/x/deposit/keeper"
	"github.com/asharansari/finsettle-chain/x/deposit/types"
)

func TestDepositBalanceMsgServerCreate(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)
	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)

	for i := 0; i < 5; i++ {
		owner, err := f.addressCodec.BytesToString([]byte{byte(i + 1), 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19})
		require.NoError(t, err)
		expected := &types.MsgCreateDepositBalance{Creator: creator,
			BalanceId: types.BalanceID(owner, "USD"),
			Owner:     owner,
			Currency:  "USD",
			Available: uint64(100 + i),
			Locked:    0,
			UpdatedAt: 1,
		}
		_, err = srv.CreateDepositBalance(f.ctx, expected)
		require.NoError(t, err)
		rst, err := f.keeper.DepositBalance.Get(f.ctx, expected.BalanceId)
		require.NoError(t, err)
		require.Equal(t, expected.Creator, rst.Creator)
	}
}

func TestDepositBalanceMsgServerUpdate(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)

	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)

	unauthorizedAddr, err := f.addressCodec.BytesToString([]byte("unauthorizedAddr___________"))
	require.NoError(t, err)
	owner, err := f.addressCodec.BytesToString([]byte("depositOwner_______________"))
	require.NoError(t, err)

	expected := &types.MsgCreateDepositBalance{Creator: creator,
		BalanceId: types.BalanceID(owner, "USD"),
		Owner:     owner,
		Currency:  "USD",
		Available: 100,
		Locked:    0,
		UpdatedAt: 1,
	}
	_, err = srv.CreateDepositBalance(f.ctx, expected)
	require.NoError(t, err)

	tests := []struct {
		desc    string
		request *types.MsgUpdateDepositBalance
		err     error
	}{
		{
			desc: "invalid address",
			request: &types.MsgUpdateDepositBalance{Creator: "invalid",
				BalanceId: strconv.Itoa(0),
			},
			err: sdkerrors.ErrInvalidAddress,
		},
		{
			desc: "unauthorized",
			request: &types.MsgUpdateDepositBalance{Creator: unauthorizedAddr,
				BalanceId: expected.BalanceId,
				Owner:     expected.Owner,
				Currency:  expected.Currency,
				Available: 90,
				Locked:    0,
				UpdatedAt: 2,
			},
			err: sdkerrors.ErrUnauthorized,
		},
		{
			desc: "key not found",
			request: &types.MsgUpdateDepositBalance{Creator: creator,
				BalanceId: strconv.Itoa(100000),
				Owner:     expected.Owner,
				Currency:  expected.Currency,
				Available: 90,
				Locked:    0,
				UpdatedAt: 2,
			},
			err: sdkerrors.ErrKeyNotFound,
		},
		{
			desc: "completed",
			request: &types.MsgUpdateDepositBalance{Creator: creator,
				BalanceId: expected.BalanceId,
				Owner:     expected.Owner,
				Currency:  expected.Currency,
				Available: 75,
				Locked:    0,
				UpdatedAt: 2,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			_, err = srv.UpdateDepositBalance(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				rst, err := f.keeper.DepositBalance.Get(f.ctx, expected.BalanceId)
				require.NoError(t, err)
				require.Equal(t, expected.Creator, rst.Creator)
			}
		})
	}
}

func TestDepositBalanceMsgServerDelete(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)

	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)

	unauthorizedAddr, err := f.addressCodec.BytesToString([]byte("unauthorizedAddr___________"))
	require.NoError(t, err)
	owner, err := f.addressCodec.BytesToString([]byte("depositDeleteOwner_________"))
	require.NoError(t, err)

	_, err = srv.CreateDepositBalance(f.ctx, &types.MsgCreateDepositBalance{Creator: creator,
		BalanceId: types.BalanceID(owner, "USD"),
		Owner:     owner,
		Currency:  "USD",
		Available: 100,
		Locked:    0,
		UpdatedAt: 1,
	})
	require.NoError(t, err)
	balanceID := types.BalanceID(owner, "USD")

	tests := []struct {
		desc    string
		request *types.MsgDeleteDepositBalance
		err     error
	}{
		{
			desc: "invalid address",
			request: &types.MsgDeleteDepositBalance{Creator: "invalid",
				BalanceId: balanceID,
			},
			err: sdkerrors.ErrInvalidAddress,
		},
		{
			desc: "unauthorized",
			request: &types.MsgDeleteDepositBalance{Creator: unauthorizedAddr,
				BalanceId: balanceID,
			},
			err: sdkerrors.ErrUnauthorized,
		},
		{
			desc: "key not found",
			request: &types.MsgDeleteDepositBalance{Creator: creator,
				BalanceId: strconv.Itoa(100000),
			},
			err: sdkerrors.ErrKeyNotFound,
		},
		{
			desc: "completed",
			request: &types.MsgDeleteDepositBalance{Creator: creator,
				BalanceId: balanceID,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			_, err = srv.DeleteDepositBalance(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				found, err := f.keeper.DepositBalance.Has(f.ctx, tc.request.BalanceId)
				require.NoError(t, err)
				require.False(t, found)
			}
		})
	}
}
