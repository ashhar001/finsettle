package keeper_test

import (
	"testing"

	"github.com/asharansari/finsettle-chain/x/deposit/types"
	"github.com/stretchr/testify/require"
)

func TestDepositLedgerLockReleaseAndSettle(t *testing.T) {
	f := initFixture(t)
	owner, err := f.addressCodec.BytesToString([]byte("ledgerOwner_______________"))
	require.NoError(t, err)
	receiver, err := f.addressCodec.BytesToString([]byte("ledgerReceiver____________"))
	require.NoError(t, err)

	balance, err := f.keeper.IssueDeposit(f.ctx, owner, owner, "USD", 1000, 1)
	require.NoError(t, err)
	require.Equal(t, uint64(1000), balance.Available)
	require.Equal(t, uint64(0), balance.Locked)

	require.NoError(t, f.keeper.LockFunds(f.ctx, owner, "USD", 300, "PAY-LOCK", 2))
	balance, err = f.keeper.GetBalance(f.ctx, owner, "USD")
	require.NoError(t, err)
	require.Equal(t, uint64(700), balance.Available)
	require.Equal(t, uint64(300), balance.Locked)

	require.NoError(t, f.keeper.ReleaseFunds(f.ctx, owner, "USD", 100, "PAY-RELEASE", 3))
	balance, err = f.keeper.GetBalance(f.ctx, owner, "USD")
	require.NoError(t, err)
	require.Equal(t, uint64(800), balance.Available)
	require.Equal(t, uint64(200), balance.Locked)

	require.NoError(t, f.keeper.SettleLockedFunds(f.ctx, owner, receiver, "USD", 200, "PAY-SETTLE", 4))
	senderBalance, err := f.keeper.GetBalance(f.ctx, owner, "USD")
	require.NoError(t, err)
	require.Equal(t, uint64(800), senderBalance.Available)
	require.Equal(t, uint64(0), senderBalance.Locked)

	receiverBalance, err := f.keeper.GetBalance(f.ctx, receiver, "USD")
	require.NoError(t, err)
	require.Equal(t, types.BalanceID(receiver, "USD"), receiverBalance.BalanceId)
	require.Equal(t, uint64(200), receiverBalance.Available)
	require.Equal(t, uint64(0), receiverBalance.Locked)
}
