package keeper

import (
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"

	"github.com/asharansari/finsettle-chain/x/payment/types"
)

type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.Codec
	addressCodec address.Codec
	// Address capable of executing a MsgUpdateParams message.
	// Typically, this should be the x/gov module account.
	authority []byte

	Schema collections.Schema
	Params collections.Item[types.Params]

	complianceKeeper  types.ComplianceKeeper
	participantKeeper types.ParticipantKeeper
	depositKeeper     types.DepositKeeper
	bankKeeper        types.BankKeeper
	PaymentRecord     collections.Map[string, types.PaymentRecord]
}

func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.Codec,
	addressCodec address.Codec,
	authority []byte,

	complianceKeeper types.ComplianceKeeper,
	participantKeeper types.ParticipantKeeper,
	depositKeeper types.DepositKeeper,
	bankKeeper types.BankKeeper,
) Keeper {
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("invalid authority address %s: %s", authority, err))
	}

	sb := collections.NewSchemaBuilder(storeService)

	k := Keeper{
		storeService: storeService,
		cdc:          cdc,
		addressCodec: addressCodec,
		authority:    authority,

		complianceKeeper:  complianceKeeper,
		participantKeeper: participantKeeper,
		depositKeeper:     depositKeeper,
		bankKeeper:        bankKeeper,
		Params:            collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
		PaymentRecord:     collections.NewMap(sb, types.PaymentRecordKey, "paymentRecord", collections.StringKey, codec.CollValue[types.PaymentRecord](cdc))}

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema

	return k
}

// GetAuthority returns the module's authority.
func (k Keeper) GetAuthority() []byte {
	return k.authority
}
