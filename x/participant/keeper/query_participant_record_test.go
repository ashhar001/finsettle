package keeper_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/cosmos/cosmos-sdk/types/query"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/asharansari/finsettle-chain/x/participant/keeper"
	"github.com/asharansari/finsettle-chain/x/participant/types"
)

func createNParticipantRecord(keeper keeper.Keeper, ctx context.Context, n int) []types.ParticipantRecord {
	items := make([]types.ParticipantRecord, n)
	for i := range items {
		items[i].ParticipantId = strconv.Itoa(i)
		items[i].LegalName = strconv.Itoa(i)
		items[i].Address = strconv.Itoa(i)
		items[i].Role = strconv.Itoa(i)
		items[i].Status = strconv.Itoa(i)
		items[i].AllowedCurrencies = strconv.Itoa(i)
		items[i].Jurisdiction = strconv.Itoa(i)
		items[i].CreatedAt = uint64(i)
		items[i].UpdatedAt = uint64(i)
		_ = keeper.ParticipantRecord.Set(ctx, items[i].ParticipantId, items[i])
	}
	return items
}

func TestParticipantRecordQuerySingle(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNParticipantRecord(f.keeper, f.ctx, 2)
	tests := []struct {
		desc     string
		request  *types.QueryGetParticipantRecordRequest
		response *types.QueryGetParticipantRecordResponse
		err      error
	}{
		{
			desc: "First",
			request: &types.QueryGetParticipantRecordRequest{
				ParticipantId: msgs[0].ParticipantId,
			},
			response: &types.QueryGetParticipantRecordResponse{ParticipantRecord: msgs[0]},
		},
		{
			desc: "Second",
			request: &types.QueryGetParticipantRecordRequest{
				ParticipantId: msgs[1].ParticipantId,
			},
			response: &types.QueryGetParticipantRecordResponse{ParticipantRecord: msgs[1]},
		},
		{
			desc: "KeyNotFound",
			request: &types.QueryGetParticipantRecordRequest{
				ParticipantId: strconv.Itoa(100000),
			},
			err: status.Error(codes.NotFound, "not found"),
		},
		{
			desc: "InvalidRequest",
			err:  status.Error(codes.InvalidArgument, "invalid request"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.desc, func(t *testing.T) {
			response, err := qs.GetParticipantRecord(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				require.EqualExportedValues(t, tc.response, response)
			}
		})
	}
}

func TestParticipantRecordQueryPaginated(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNParticipantRecord(f.keeper, f.ctx, 5)

	request := func(next []byte, offset, limit uint64, total bool) *types.QueryAllParticipantRecordRequest {
		return &types.QueryAllParticipantRecordRequest{
			Pagination: &query.PageRequest{
				Key:        next,
				Offset:     offset,
				Limit:      limit,
				CountTotal: total,
			},
		}
	}
	t.Run("ByOffset", func(t *testing.T) {
		step := 2
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListParticipantRecord(f.ctx, request(nil, uint64(i), uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.ParticipantRecord), step)
			require.Subset(t, msgs, resp.ParticipantRecord)
		}
	})
	t.Run("ByKey", func(t *testing.T) {
		step := 2
		var next []byte
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListParticipantRecord(f.ctx, request(next, 0, uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.ParticipantRecord), step)
			require.Subset(t, msgs, resp.ParticipantRecord)
			next = resp.Pagination.NextKey
		}
	})
	t.Run("Total", func(t *testing.T) {
		resp, err := qs.ListParticipantRecord(f.ctx, request(nil, 0, 0, true))
		require.NoError(t, err)
		require.Equal(t, len(msgs), int(resp.Pagination.Total))
		require.EqualExportedValues(t, msgs, resp.ParticipantRecord)
	})
	t.Run("InvalidRequest", func(t *testing.T) {
		_, err := qs.ListParticipantRecord(f.ctx, nil)
		require.ErrorIs(t, err, status.Error(codes.InvalidArgument, "invalid request"))
	})
}
