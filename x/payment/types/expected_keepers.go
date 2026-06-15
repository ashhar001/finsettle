package types

import (
	"context"

	"cosmossdk.io/core/address"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

type ComplianceKeeper interface {
	IsAccountApproved(context.Context, string) error
}

type ParticipantKeeper interface {
	IsParticipantActive(context.Context, string, string) error
}

type DepositKeeper interface {
	LockFunds(context.Context, string, string, uint64, string, uint64) error
	ReleaseFunds(context.Context, string, string, uint64, string, uint64) error
	SettleLockedFunds(context.Context, string, string, string, uint64, string, uint64) error
}

// AuthKeeper defines the expected interface for the Auth module.
type AuthKeeper interface {
	AddressCodec() address.Codec
	GetAccount(context.Context, sdk.AccAddress) sdk.AccountI // only used for simulation
	// Methods imported from account should be defined here
}

// BankKeeper defines the expected interface for the Bank module.
type BankKeeper interface {
	SpendableCoins(context.Context, sdk.AccAddress) sdk.Coins
	// Methods imported from bank should be defined here
}

// ParamSubspace defines the expected Subspace interface for parameters.
type ParamSubspace interface {
	Get(context.Context, []byte, interface{})
	Set(context.Context, []byte, interface{})
}
