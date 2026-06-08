package keeper_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/cosmos/cosmos-sdk/types/query"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/asharansari/finsettle-chain/x/compliance/keeper"
	"github.com/asharansari/finsettle-chain/x/compliance/types"
)

func createNComplianceAccount(keeper keeper.Keeper, ctx context.Context, n int) []types.ComplianceAccount {
	items := make([]types.ComplianceAccount, n)
	for i := range items {
		items[i].Address = strconv.Itoa(i)
		items[i].KycStatus = strconv.Itoa(i)
		items[i].RiskTier = strconv.Itoa(i)
		items[i].IsFrozen = true
		items[i].UpdatedAt = uint64(i)
		_ = keeper.ComplianceAccount.Set(ctx, items[i].Address, items[i])
	}
	return items
}

func TestComplianceAccountQuerySingle(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNComplianceAccount(f.keeper, f.ctx, 2)
	tests := []struct {
		desc     string
		request  *types.QueryGetComplianceAccountRequest
		response *types.QueryGetComplianceAccountResponse
		err      error
	}{
		{
			desc: "First",
			request: &types.QueryGetComplianceAccountRequest{
				Address: msgs[0].Address,
			},
			response: &types.QueryGetComplianceAccountResponse{ComplianceAccount: msgs[0]},
		},
		{
			desc: "Second",
			request: &types.QueryGetComplianceAccountRequest{
				Address: msgs[1].Address,
			},
			response: &types.QueryGetComplianceAccountResponse{ComplianceAccount: msgs[1]},
		},
		{
			desc: "KeyNotFound",
			request: &types.QueryGetComplianceAccountRequest{
				Address: strconv.Itoa(100000),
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
			response, err := qs.GetComplianceAccount(f.ctx, tc.request)
			if tc.err != nil {
				require.ErrorIs(t, err, tc.err)
			} else {
				require.NoError(t, err)
				require.EqualExportedValues(t, tc.response, response)
			}
		})
	}
}

func TestComplianceAccountQueryPaginated(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)
	msgs := createNComplianceAccount(f.keeper, f.ctx, 5)

	request := func(next []byte, offset, limit uint64, total bool) *types.QueryAllComplianceAccountRequest {
		return &types.QueryAllComplianceAccountRequest{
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
			resp, err := qs.ListComplianceAccount(f.ctx, request(nil, uint64(i), uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.ComplianceAccount), step)
			require.Subset(t, msgs, resp.ComplianceAccount)
		}
	})
	t.Run("ByKey", func(t *testing.T) {
		step := 2
		var next []byte
		for i := 0; i < len(msgs); i += step {
			resp, err := qs.ListComplianceAccount(f.ctx, request(next, 0, uint64(step), false))
			require.NoError(t, err)
			require.LessOrEqual(t, len(resp.ComplianceAccount), step)
			require.Subset(t, msgs, resp.ComplianceAccount)
			next = resp.Pagination.NextKey
		}
	})
	t.Run("Total", func(t *testing.T) {
		resp, err := qs.ListComplianceAccount(f.ctx, request(nil, 0, 0, true))
		require.NoError(t, err)
		require.Equal(t, len(msgs), int(resp.Pagination.Total))
		require.EqualExportedValues(t, msgs, resp.ComplianceAccount)
	})
	t.Run("InvalidRequest", func(t *testing.T) {
		_, err := qs.ListComplianceAccount(f.ctx, nil)
		require.ErrorIs(t, err, status.Error(codes.InvalidArgument, "invalid request"))
	})
}
