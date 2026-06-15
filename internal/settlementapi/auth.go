package settlementapi

import (
	"errors"
	"net/http"
	"strings"
)

const (
	RoleOperator          = "OPERATOR"
	RoleComplianceOfficer = "COMPLIANCE_OFFICER"
	RoleTreasury          = "TREASURY"
	RoleSettlementMaker   = "SETTLEMENT_MAKER"
	RoleSettlementChecker = "SETTLEMENT_CHECKER"
)

type Principal struct {
	User string
	Role string
}

func principalFromRequest(r *http.Request) (Principal, error) {
	principal := Principal{
		User: strings.TrimSpace(r.Header.Get("X-FinSettle-User")),
		Role: strings.ToUpper(strings.TrimSpace(r.Header.Get("X-FinSettle-Role"))),
	}
	if principal.User == "" {
		return Principal{}, errors.New("X-FinSettle-User header is required")
	}
	if principal.Role == "" {
		return Principal{}, errors.New("X-FinSettle-Role header is required")
	}
	return principal, nil
}

func requireRole(r *http.Request, allowed ...string) (Principal, error) {
	principal, err := principalFromRequest(r)
	if err != nil {
		return Principal{}, err
	}
	for _, role := range allowed {
		if principal.Role == role {
			return principal, nil
		}
	}
	return Principal{}, errors.New("principal role is not authorized for this operation")
}
