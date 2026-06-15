package types

import "strings"

const (
	EventTypeParticipantRegistered = "participant_registered"
	EventTypeParticipantUpdated    = "participant_updated"
	EventTypeParticipantSuspended  = "participant_suspended"
	EventTypeParticipantDeleted    = "participant_deleted"

	AttributeKeyCreator           = "creator"
	AttributeKeyParticipantID     = "participant_id"
	AttributeKeyLegalName         = "legal_name"
	AttributeKeyAddress           = "address"
	AttributeKeyRole              = "role"
	AttributeKeyStatus            = "status"
	AttributeKeyAllowedCurrencies = "allowed_currencies"
	AttributeKeyJurisdiction      = "jurisdiction"
	AttributeKeyCreatedAt         = "created_at"
	AttributeKeyUpdatedAt         = "updated_at"

	ParticipantRoleBank      = "BANK"
	ParticipantRoleFintech   = "FINTECH"
	ParticipantRoleRegulator = "REGULATOR"
	ParticipantRoleOperator  = "OPERATOR"

	ParticipantStatusActive    = "ACTIVE"
	ParticipantStatusSuspended = "SUSPENDED"
	ParticipantStatusPending   = "PENDING"
)

func NormalizeCSV(value string) string {
	parts := strings.Split(value, ",")
	normalized := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.ToUpper(strings.TrimSpace(part))
		if part != "" {
			normalized = append(normalized, part)
		}
	}
	return strings.Join(normalized, ",")
}

func IsValidParticipantRole(role string) bool {
	switch strings.ToUpper(strings.TrimSpace(role)) {
	case ParticipantRoleBank, ParticipantRoleFintech, ParticipantRoleRegulator, ParticipantRoleOperator:
		return true
	default:
		return false
	}
}

func IsValidParticipantStatus(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case ParticipantStatusActive, ParticipantStatusSuspended, ParticipantStatusPending:
		return true
	default:
		return false
	}
}

func AllowsCurrency(allowedCurrencies string, currency string) bool {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if currency == "" {
		return false
	}
	for _, allowed := range strings.Split(allowedCurrencies, ",") {
		allowed = strings.ToUpper(strings.TrimSpace(allowed))
		if allowed == "*" || allowed == currency {
			return true
		}
	}
	return false
}
