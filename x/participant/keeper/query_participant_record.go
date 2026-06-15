package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"
	"github.com/asharansari/finsettle-chain/x/participant/types"
	"github.com/cosmos/cosmos-sdk/types/query"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (q queryServer) ListParticipantRecord(ctx context.Context, req *types.QueryAllParticipantRecordRequest) (*types.QueryAllParticipantRecordResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	participantRecords, pageRes, err := query.CollectionPaginate(
		ctx,
		q.k.ParticipantRecord,
		req.Pagination,
		func(_ string, value types.ParticipantRecord) (types.ParticipantRecord, error) {
			return value, nil
		},
	)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &types.QueryAllParticipantRecordResponse{ParticipantRecord: participantRecords, Pagination: pageRes}, nil
}

func (q queryServer) GetParticipantRecord(ctx context.Context, req *types.QueryGetParticipantRecordRequest) (*types.QueryGetParticipantRecordResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	val, err := q.k.ParticipantRecord.Get(ctx, req.ParticipantId)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "not found")
		}

		return nil, status.Error(codes.Internal, "internal error")
	}

	return &types.QueryGetParticipantRecordResponse{ParticipantRecord: val}, nil
}
