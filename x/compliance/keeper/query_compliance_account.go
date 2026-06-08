package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	"github.com/asharansari/finsettle-chain/x/compliance/types"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (q queryServer) ListComplianceAccount(ctx context.Context, req *types.QueryAllComplianceAccountRequest) (*types.QueryAllComplianceAccountResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	complianceAccounts, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.ComplianceAccount,
		req.Pagination,
		func(_ string, value types.ComplianceAccount) (types.ComplianceAccount, error) {
			return value, nil
		},
	)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllComplianceAccountResponse{ComplianceAccount: complianceAccounts, Pagination: pageRes}, nil
}

func (q queryServer) GetComplianceAccount(ctx context.Context, req *types.QueryGetComplianceAccountRequest) (*types.QueryGetComplianceAccountResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	val, err := q.k.ComplianceAccount.Get(ctx, req.Address)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "not found")
		}

		return nil, status.Error(codes.Internal, "internal error")
	}

	return &types.QueryGetComplianceAccountResponse{ComplianceAccount: val}, nil
}
