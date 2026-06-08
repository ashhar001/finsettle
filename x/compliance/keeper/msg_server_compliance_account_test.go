package keeper_test

import (
	"testing"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"

	"github.com/asharansari/finsettle-chain/x/compliance/keeper"
	"github.com/asharansari/finsettle-chain/x/compliance/types"
)

func TestComplianceAccountMsgServerCreate(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)
	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)

	for i := 0; i < 5; i++ {
		address, err := f.addressCodec.BytesToString([]byte{byte(i + 1), 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19})
		require.NoError(t, err)
		expected := &types.MsgCreateComplianceAccount{Creator: creator,
			Address:   address,
			KycStatus: types.KycStatusApproved,
			RiskTier:  types.RiskTierLow,
		}
		_, err = srv.CreateComplianceAccount(f.ctx, expected)
		require.NoError(t, err)
		rst, err := f.keeper.ComplianceAccount.Get(f.ctx, expected.Address)
		require.NoError(t, err)
		require.Equal(t, expected.Creator, rst.Creator)
	}
}

func TestComplianceAccountMsgServerUpdate(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)

	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)

	unauthorizedAddr, err := f.addressCodec.BytesToString([]byte("unauthorizedAddr___________"))
	require.NoError(t, err)
	targetAddress, err := f.addressCodec.BytesToString([]byte("targetAddr_________________"))
	require.NoError(t, err)
	missingAddress, err := f.addressCodec.BytesToString([]byte("missingAddr________________"))
	require.NoError(t, err)

	expected := &types.MsgCreateComplianceAccount{Creator: creator,
		Address:   targetAddress,
		KycStatus: types.KycStatusApproved,
		RiskTier:  types.RiskTierLow,
	}
	_, err = srv.CreateComplianceAccount(f.ctx, expected)
	require.NoError(t, err)

	tests := []struct {
		desc    string
		request *types.MsgUpdateComplianceAccount
		err     error
	}{
		{
			desc: "invalid address",
			request: &types.MsgUpdateComplianceAccount{Creator: "invalid",
				Address:   targetAddress,
				KycStatus: types.KycStatusApproved,
				RiskTier:  types.RiskTierLow,
			},
			err: sdkerrors.ErrInvalidAddress,
		},
		{
			desc: "invalid compliance account address",
			request: &types.MsgUpdateComplianceAccount{Creator: creator,
				Address:   "invalid",
				KycStatus: types.KycStatusApproved,
				RiskTier:  types.RiskTierLow,
			},
			err: sdkerrors.ErrInvalidAddress,
		},
		{
			desc: "invalid kyc status",
			request: &types.MsgUpdateComplianceAccount{Creator: creator,
				Address:   targetAddress,
				KycStatus: "BAD",
				RiskTier:  types.RiskTierLow,
			},
			err: sdkerrors.ErrInvalidRequest,
		},
		{
			desc: "invalid risk tier",
			request: &types.MsgUpdateComplianceAccount{Creator: creator,
				Address:   targetAddress,
				KycStatus: types.KycStatusApproved,
				RiskTier:  "BAD",
			},
			err: sdkerrors.ErrInvalidRequest,
		},
		{
			desc: "unauthorized",
			request: &types.MsgUpdateComplianceAccount{Creator: unauthorizedAddr,
				Address:   targetAddress,
				KycStatus: types.KycStatusApproved,
				RiskTier:  types.RiskTierLow,
			},
			err: sdkerrors.ErrUnauthorized,
		},
		{
			desc: "key not found",
			request: &types.MsgUpdateComplianceAccount{Creator: creator,
				Address:   missingAddress,
				KycStatus: types.KycStatusApproved,
				RiskTier:  types.RiskTierLow,
			},
			err: sdkerrors.ErrKeyNotFound,
		},
		{
			desc: "completed",
			request: &types.MsgUpdateComplianceAccount{Creator: creator,
				Address:   targetAddress,
				KycStatus: types.KycStatusPending,
				RiskTier:  types.RiskTierMedium,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			_, err = srv.UpdateComplianceAccount(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				rst, err := f.keeper.ComplianceAccount.Get(f.ctx, expected.Address)
				require.NoError(t, err)
				require.Equal(t, expected.Creator, rst.Creator)
			}
		})
	}
}

func TestComplianceAccountMsgServerDelete(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)

	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)

	unauthorizedAddr, err := f.addressCodec.BytesToString([]byte("unauthorizedAddr___________"))
	require.NoError(t, err)
	targetAddress, err := f.addressCodec.BytesToString([]byte("targetAddr_________________"))
	require.NoError(t, err)
	missingAddress, err := f.addressCodec.BytesToString([]byte("missingAddr________________"))
	require.NoError(t, err)

	_, err = srv.CreateComplianceAccount(f.ctx, &types.MsgCreateComplianceAccount{Creator: creator,
		Address:   targetAddress,
		KycStatus: types.KycStatusApproved,
		RiskTier:  types.RiskTierLow,
	})
	require.NoError(t, err)

	tests := []struct {
		desc    string
		request *types.MsgDeleteComplianceAccount
		err     error
	}{
		{
			desc: "invalid address",
			request: &types.MsgDeleteComplianceAccount{Creator: "invalid",
				Address: targetAddress,
			},
			err: sdkerrors.ErrInvalidAddress,
		},
		{
			desc: "unauthorized",
			request: &types.MsgDeleteComplianceAccount{Creator: unauthorizedAddr,
				Address: targetAddress,
			},
			err: sdkerrors.ErrUnauthorized,
		},
		{
			desc: "key not found",
			request: &types.MsgDeleteComplianceAccount{Creator: creator,
				Address: missingAddress,
			},
			err: sdkerrors.ErrKeyNotFound,
		},
		{
			desc: "completed",
			request: &types.MsgDeleteComplianceAccount{Creator: creator,
				Address: targetAddress,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			_, err = srv.DeleteComplianceAccount(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				found, err := f.keeper.ComplianceAccount.Has(f.ctx, tc.request.Address)
				require.NoError(t, err)
				require.False(t, found)
			}
		})
	}
}
