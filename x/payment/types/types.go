package types

const (
	EventTypePaymentCreated = "payment_created"
	EventTypePaymentUpdated = "payment_updated"
	EventTypePaymentDeleted = "payment_deleted"

	AttributeKeyCreator        = "creator"
	AttributeKeyPaymentID      = "payment_id"
	AttributeKeySender         = "sender"
	AttributeKeyReceiver       = "receiver"
	AttributeKeyAmount         = "amount"
	AttributeKeyCurrency       = "currency"
	AttributeKeyPreviousStatus = "previous_status"
	AttributeKeyStatus         = "status"
	AttributeKeyMetadataHash   = "metadata_hash"
	AttributeKeyCreatedAt      = "created_at"
	AttributeKeySettledAt      = "settled_at"
	AttributeKeyInstructionID  = "instruction_id"
	AttributeKeyEndToEndID     = "end_to_end_id"
	AttributeKeyClientRefID    = "client_reference_id"
	AttributeKeyIdempotencyKey = "idempotency_key"
	AttributeKeyDebtorAgent    = "debtor_agent"
	AttributeKeyCreditorAgent  = "creditor_agent"
	AttributeKeySettlementRail = "settlement_rail"
	AttributeKeyCreatedBy      = "created_by"
	AttributeKeyApprovedBy     = "approved_by"
	AttributeKeySettledBy      = "settled_by"

	PaymentStatusCreated   = "CREATED"
	PaymentStatusApproved  = "APPROVED"
	PaymentStatusSettled   = "SETTLED"
	PaymentStatusCancelled = "CANCELLED"
	PaymentStatusRejected  = "REJECTED"
)

func IsValidPaymentStatus(status string) bool {
	switch status {
	case PaymentStatusCreated, PaymentStatusApproved, PaymentStatusSettled, PaymentStatusCancelled, PaymentStatusRejected:
		return true
	default:
		return false
	}
}

func IsValidPaymentStatusTransition(from string, to string) bool {
	switch from {
	case PaymentStatusCreated:
		return to == PaymentStatusApproved || to == PaymentStatusCancelled || to == PaymentStatusRejected
	case PaymentStatusApproved:
		return to == PaymentStatusSettled || to == PaymentStatusCancelled || to == PaymentStatusRejected
	default:
		return false
	}
}
