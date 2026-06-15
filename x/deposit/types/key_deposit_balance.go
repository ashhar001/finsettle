package types

import "cosmossdk.io/collections"

// DepositBalanceKey is the prefix to retrieve all DepositBalance
var DepositBalanceKey = collections.NewPrefix("depositBalance/value/")
