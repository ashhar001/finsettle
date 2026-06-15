package types

import (
	"fmt"
	"strings"
)

const (
	EventTypeDepositIssued   = "deposit_issued"
	EventTypeDepositRedeemed = "deposit_redeemed"
	EventTypeDepositLocked   = "deposit_locked"
	EventTypeDepositReleased = "deposit_released"
	EventTypeDepositSettled  = "deposit_settled"
	EventTypeDepositDeleted  = "deposit_deleted"

	AttributeKeyCreator   = "creator"
	AttributeKeyBalanceID = "balance_id"
	AttributeKeyOwner     = "owner"
	AttributeKeyCurrency  = "currency"
	AttributeKeyAvailable = "available"
	AttributeKeyLocked    = "locked"
	AttributeKeyAmount    = "amount"
	AttributeKeyPaymentID = "payment_id"
	AttributeKeyUpdatedAt = "updated_at"
)

func BalanceID(owner string, currency string) string {
	return fmt.Sprintf("%s|%s", strings.TrimSpace(owner), NormalizeCurrency(currency))
}

func NormalizeCurrency(currency string) string {
	return strings.ToUpper(strings.TrimSpace(currency))
}
