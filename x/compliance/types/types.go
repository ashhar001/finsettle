package types

const (
	EventTypeComplianceAccountCreated = "compliance_account_created"
	EventTypeComplianceAccountUpdated = "compliance_account_updated"
	EventTypeComplianceAccountDeleted = "compliance_account_deleted"

	AttributeKeyCreator   = "creator"
	AttributeKeyAddress   = "address"
	AttributeKeyKycStatus = "kyc_status"
	AttributeKeyRiskTier  = "risk_tier"
	AttributeKeyIsFrozen  = "is_frozen"
	AttributeKeyUpdatedAt = "updated_at"

	KycStatusPending  = "PENDING"
	KycStatusApproved = "APPROVED"
	KycStatusRejected = "REJECTED"

	RiskTierLow    = "LOW"
	RiskTierMedium = "MEDIUM"
	RiskTierHigh   = "HIGH"
)

func IsValidKycStatus(status string) bool {
	switch status {
	case KycStatusPending, KycStatusApproved, KycStatusRejected:
		return true
	default:
		return false
	}
}

func IsValidRiskTier(tier string) bool {
	switch tier {
	case RiskTierLow, RiskTierMedium, RiskTierHigh:
		return true
	default:
		return false
	}
}
