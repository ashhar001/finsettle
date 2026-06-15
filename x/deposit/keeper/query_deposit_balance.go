package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	"github.com/asharansari/finsettle-chain/x/deposit/types"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (q queryServer) ListDepositBalance(ctx context.Context, req *types.QueryAllDepositBalanceRequest) (*types.QueryAllDepositBalanceResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	depositBalances, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.DepositBalance,
		req.Pagination,
		func(_ string, value types.DepositBalance) (types.DepositBalance, error) {
			return value, nil
		},
	)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllDepositBalanceResponse{DepositBalance: depositBalances, Pagination: pageRes}, nil
}

func (q queryServer) GetDepositBalance(ctx context.Context, req *types.QueryGetDepositBalanceRequest) (*types.QueryGetDepositBalanceResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	val, err := q.k.DepositBalance.Get(ctx, req.BalanceId)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "not found")
		}

		return nil, status.Error(codes.Internal, "internal error")
	}

	return &types.QueryGetDepositBalanceResponse{DepositBalance: val}, nil
}
