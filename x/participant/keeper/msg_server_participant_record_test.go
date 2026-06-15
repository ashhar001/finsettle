package keeper_test

import (
	"strconv"
	"testing"

	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	"github.com/stretchr/testify/require"

	"github.com/asharansari/finsettle-chain/x/participant/keeper"
	"github.com/asharansari/finsettle-chain/x/participant/types"
)

func TestParticipantRecordMsgServerCreate(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)
	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)

	for i := 0; i < 5; i++ {
		address, err := f.addressCodec.BytesToString([]byte{byte(i + 1), 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19})
		require.NoError(t, err)
		expected := &types.MsgCreateParticipantRecord{Creator: creator,
			ParticipantId:     strconv.Itoa(i),
			LegalName:         "Bank " + strconv.Itoa(i),
			Address:           address,
			Role:              types.ParticipantRoleBank,
			Status:            types.ParticipantStatusActive,
			AllowedCurrencies: "USD,EUR",
			Jurisdiction:      "US",
			CreatedAt:         1,
			UpdatedAt:         1,
		}
		_, err = srv.CreateParticipantRecord(f.ctx, expected)
		require.NoError(t, err)
		rst, err := f.keeper.ParticipantRecord.Get(f.ctx, expected.ParticipantId)
		require.NoError(t, err)
		require.Equal(t, expected.Creator, rst.Creator)
	}
}

func TestParticipantRecordMsgServerUpdate(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)

	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)

	unauthorizedAddr, err := f.addressCodec.BytesToString([]byte("unauthorizedAddr___________"))
	require.NoError(t, err)
	participantAddr, err := f.addressCodec.BytesToString([]byte("participantAddr____________"))
	require.NoError(t, err)

	expected := &types.MsgCreateParticipantRecord{Creator: creator,
		ParticipantId:     strconv.Itoa(0),
		LegalName:         "Settlement Bank",
		Address:           participantAddr,
		Role:              types.ParticipantRoleBank,
		Status:            types.ParticipantStatusActive,
		AllowedCurrencies: "USD,EUR",
		Jurisdiction:      "US",
		CreatedAt:         1,
		UpdatedAt:         1,
	}
	_, err = srv.CreateParticipantRecord(f.ctx, expected)
	require.NoError(t, err)

	tests := []struct {
		desc    string
		request *types.MsgUpdateParticipantRecord
		err     error
	}{
		{
			desc: "invalid address",
			request: &types.MsgUpdateParticipantRecord{Creator: "invalid",
				ParticipantId: strconv.Itoa(0),
			},
			err: sdkerrors.ErrInvalidAddress,
		},
		{
			desc: "unauthorized",
			request: &types.MsgUpdateParticipantRecord{Creator: unauthorizedAddr,
				ParticipantId:     strconv.Itoa(0),
				LegalName:         expected.LegalName,
				Address:           expected.Address,
				Role:              expected.Role,
				Status:            expected.Status,
				AllowedCurrencies: expected.AllowedCurrencies,
				Jurisdiction:      expected.Jurisdiction,
				CreatedAt:         expected.CreatedAt,
				UpdatedAt:         2,
			},
			err: sdkerrors.ErrUnauthorized,
		},
		{
			desc: "key not found",
			request: &types.MsgUpdateParticipantRecord{Creator: creator,
				ParticipantId:     strconv.Itoa(100000),
				LegalName:         expected.LegalName,
				Address:           expected.Address,
				Role:              expected.Role,
				Status:            expected.Status,
				AllowedCurrencies: expected.AllowedCurrencies,
				Jurisdiction:      expected.Jurisdiction,
				CreatedAt:         expected.CreatedAt,
				UpdatedAt:         2,
			},
			err: sdkerrors.ErrKeyNotFound,
		},
		{
			desc: "completed",
			request: &types.MsgUpdateParticipantRecord{Creator: creator,
				ParticipantId:     strconv.Itoa(0),
				LegalName:         expected.LegalName,
				Address:           expected.Address,
				Role:              expected.Role,
				Status:            types.ParticipantStatusSuspended,
				AllowedCurrencies: expected.AllowedCurrencies,
				Jurisdiction:      expected.Jurisdiction,
				CreatedAt:         expected.CreatedAt,
				UpdatedAt:         2,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			_, err = srv.UpdateParticipantRecord(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				rst, err := f.keeper.ParticipantRecord.Get(f.ctx, expected.ParticipantId)
				require.NoError(t, err)
				require.Equal(t, expected.Creator, rst.Creator)
			}
		})
	}
}

func TestParticipantRecordMsgServerDelete(t *testing.T) {
	f := initFixture(t)
	srv := keeper.NewMsgServerImpl(f.keeper)

	creator, err := f.addressCodec.BytesToString([]byte("signerAddr__________________"))
	require.NoError(t, err)

	unauthorizedAddr, err := f.addressCodec.BytesToString([]byte("unauthorizedAddr___________"))
	require.NoError(t, err)
	participantAddr, err := f.addressCodec.BytesToString([]byte("participantDeleteAddr______"))
	require.NoError(t, err)

	_, err = srv.CreateParticipantRecord(f.ctx, &types.MsgCreateParticipantRecord{Creator: creator,
		ParticipantId:     strconv.Itoa(0),
		LegalName:         "Delete Bank",
		Address:           participantAddr,
		Role:              types.ParticipantRoleBank,
		Status:            types.ParticipantStatusActive,
		AllowedCurrencies: "USD",
		Jurisdiction:      "US",
		CreatedAt:         1,
		UpdatedAt:         1,
	})
	require.NoError(t, err)

	tests := []struct {
		desc    string
		request *types.MsgDeleteParticipantRecord
		err     error
	}{
		{
			desc: "invalid address",
			request: &types.MsgDeleteParticipantRecord{Creator: "invalid",
				ParticipantId: strconv.Itoa(0),
			},
			err: sdkerrors.ErrInvalidAddress,
		},
		{
			desc: "unauthorized",
			request: &types.MsgDeleteParticipantRecord{Creator: unauthorizedAddr,
				ParticipantId: strconv.Itoa(0),
			},
			err: sdkerrors.ErrUnauthorized,
		},
		{
			desc: "key not found",
			request: &types.MsgDeleteParticipantRecord{Creator: creator,
				ParticipantId: strconv.Itoa(100000),
			},
			err: sdkerrors.ErrKeyNotFound,
		},
		{
			desc: "completed",
			request: &types.MsgDeleteParticipantRecord{Creator: creator,
				ParticipantId: strconv.Itoa(0),
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			_, err = srv.DeleteParticipantRecord(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				found, err := f.keeper.ParticipantRecord.Has(f.ctx, tc.request.ParticipantId)
				require.NoError(t, err)
				require.False(t, found)
			}
		})
	}
}
