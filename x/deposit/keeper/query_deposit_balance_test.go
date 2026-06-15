package keeper_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/cosmos/cosmos-sdk/types/query"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/asharansari/finsettle-chain/x/deposit/keeper"
	"github.com/asharansari/finsettle-chain/x/deposit/types"
)

func createNDepositBalance(keeper keeper.Keeper, ctx context.Context, n int) []types.DepositBalance {
	items := make([]types.DepositBalance, n)
	for i := range items {
		items[i].BalanceId = strconv.Itoa(i)
		items[i].Owner = strconv.Itoa(i)
		items[i].Currency = strconv.Itoa(i)
		items[i].Available = uint64(i)
		items[i].Locked = uint64(i)
		items[i].UpdatedAt = uint64(i)
		_ = keeper.DepositBalance.Set(ctx, items[i].BalanceId, items[i])
	}
	return items
}

func TestDepositBalanceQuerySingle(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNDepositBalance(f.keeper, f.ctx, 2)
	tests := []struct {
		desc     string
		request  *types.QueryGetDepositBalanceRequest
		response *types.QueryGetDepositBalanceResponse
		err      error
	}{
		{
			desc: "First",
			request: &types.QueryGetDepositBalanceRequest{
				BalanceId: msgs[0].BalanceId,
			},
			response: &types.QueryGetDepositBalanceResponse{DepositBalance: msgs[0]},
		},
		{
			desc: "Second",
			request: &types.QueryGetDepositBalanceRequest{
				BalanceId: msgs[1].BalanceId,
			},
			response: &types.QueryGetDepositBalanceResponse{DepositBalance: msgs[1]},
		},
		{
			desc: "KeyNotFound",
			request: &types.QueryGetDepositBalanceRequest{
				BalanceId: strconv.Itoa(100000),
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
			response, err := qs.GetDepositBalance(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				require.EqualExportedValues(t, tc.response, response)
			}
		})
	}
}

func TestDepositBalanceQueryPaginated(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNDepositBalance(f.keeper, f.ctx, 5)

	request := func(next []byte, offset, limit uint64, total bool) *types.QueryAllDepositBalanceRequest {
		return &types.QueryAllDepositBalanceRequest{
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
			resp, err := qs.ListDepositBalance(f.ctx, request(nil, uint64(i), uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.DepositBalance), step)
			require.Subset(t, msgs, resp.DepositBalance)
		}
	})
	t.Run("ByKey", func(t *testing.T) {
		step := 2
		var next []byte
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListDepositBalance(f.ctx, request(next, 0, uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.DepositBalance), step)
			require.Subset(t, msgs, resp.DepositBalance)
			next = resp.Pagination.NextKey
		}
	})
	t.Run("Total", func(t *testing.T) {
		resp, err := qs.ListDepositBalance(f.ctx, request(nil, 0, 0, true))
		require.NoError(t, err)
		require.Equal(t, len(msgs), int(resp.Pagination.Total))
		require.EqualExportedValues(t, msgs, resp.DepositBalance)
	})
	t.Run("InvalidRequest", func(t *testing.T) {
		_, err := qs.ListDepositBalance(f.ctx, nil)
		require.ErrorIs(t, err, status.Error(codes.InvalidArgument, "invalid request"))
	})
}
