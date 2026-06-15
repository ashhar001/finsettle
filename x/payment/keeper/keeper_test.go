package keeper_test

import (
	"context"
	"testing"

	"cosmossdk.io/core/address"
	storetypes "cosmossdk.io/store/types"
	addresscodec "github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	sdkerrors "github.com/cosmos/cosmos-sdk/types/errors"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/asharansari/finsettle-chain/x/payment/keeper"
	module "github.com/asharansari/finsettle-chain/x/payment/module"
	"github.com/asharansari/finsettle-chain/x/payment/types"
)

type fixture struct {
	ctx          context.Context
	keeper       keeper.Keeper
	addressCodec address.Codec
}

type fakeComplianceKeeper struct {
	rejected map[string]bool
}

type fakeDepositKeeper struct {
	locked   map[string]uint64
	released map[string]uint64
	settled  map[string]uint64
}

func (f fakeComplianceKeeper) IsAccountApproved(_ context.Context, address string) error {
	if f.rejected[address] {
		return sdkerrors.ErrUnauthorized
	}
	return nil
}

func (f fakeDepositKeeper) LockFunds(_ context.Context, _ string, _ string, amount uint64, paymentID string, _ uint64) error {
	f.locked[paymentID] += amount
	return nil
}

func (f fakeDepositKeeper) ReleaseFunds(_ context.Context, _ string, _ string, amount uint64, paymentID string, _ uint64) error {
	f.released[paymentID] += amount
	return nil
}

func (f fakeDepositKeeper) SettleLockedFunds(_ context.Context, _ string, _ string, _ string, amount uint64, paymentID string, _ uint64) error {
	f.settled[paymentID] += amount
	return nil
}

func initFixture(t *testing.T) *fixture {
	t.Helper()

	encCfg := moduletestutil.MakeTestEncodingConfig(module.AppModule{})
	addressCodec := addresscodec.NewBech32Codec(sdk.GetConfig().GetBech32AccountAddrPrefix())
	storeKey := storetypes.NewKVStoreKey(types.StoreKey)

	storeService := runtime.NewKVStoreService(storeKey)
	ctx := testutil.DefaultContextWithDB(t, storeKey, storetypes.NewTransientStoreKey("transient_test")).Ctx

	authority := authtypes.NewModuleAddress(types.GovModuleName)

	k := keeper.NewKeeper(
		storeService,
		encCfg.Codec,
		addressCodec,
		authority,
		fakeComplianceKeeper{rejected: map[string]bool{}},
		nil,
		fakeDepositKeeper{locked: map[string]uint64{}, released: map[string]uint64{}, settled: map[string]uint64{}},
		nil,
	)

	// Initialize params
	if err := k.Params.Set(ctx, types.DefaultParams()); err != nil {
		t.Fatalf("failed to set params: %v", err)
	}

	return &fixture{
		ctx:          ctx,
		keeper:       k,
		addressCodec: addressCodec,
	}
}
