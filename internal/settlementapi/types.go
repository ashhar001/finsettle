package settlementapi

type ComplianceAccountRequest struct {
	Address   string `json:"address"`
	KYCStatus string `json:"kycStatus"`
	RiskTier  string `json:"riskTier"`
	IsFrozen  bool   `json:"isFrozen"`
	UpdatedAt uint64 `json:"updatedAt"`
}

type ParticipantRequest struct {
	ParticipantID     string `json:"participantId"`
	LegalName         string `json:"legalName"`
	Address           string `json:"address"`
	Role              string `json:"role"`
	Status            string `json:"status"`
	AllowedCurrencies string `json:"allowedCurrencies"`
	Jurisdiction      string `json:"jurisdiction"`
	CreatedAt         uint64 `json:"createdAt"`
	UpdatedAt         uint64 `json:"updatedAt"`
}

type DepositIssueRequest struct {
	Owner     string `json:"owner"`
	Currency  string `json:"currency"`
	Amount    uint64 `json:"amount"`
	UpdatedAt uint64 `json:"updatedAt"`
}

type CreatePaymentRequest struct {
	PaymentID         string `json:"paymentId"`
	Sender            string `json:"sender"`
	Receiver          string `json:"receiver"`
	Amount            uint64 `json:"amount"`
	Currency          string `json:"currency"`
	MetadataHash      string `json:"metadataHash"`
	CreatedAt         uint64 `json:"createdAt"`
	InstructionID     string `json:"instructionId"`
	EndToEndID        string `json:"endToEndId"`
	ClientReferenceID string `json:"clientReferenceId"`
	IdempotencyKey    string `json:"idempotencyKey"`
	DebtorAgent       string `json:"debtorAgent"`
	CreditorAgent     string `json:"creditorAgent"`
	SettlementRail    string `json:"settlementRail"`
	CreatedBy         string `json:"createdBy"`
	ApprovedBy        string `json:"approvedBy"`
	SettledBy         string `json:"settledBy"`
}

type UpdatePaymentRequest struct {
	Sender            string `json:"sender"`
	Receiver          string `json:"receiver"`
	Amount            uint64 `json:"amount"`
	Currency          string `json:"currency"`
	MetadataHash      string `json:"metadataHash"`
	CreatedAt         uint64 `json:"createdAt"`
	SettledAt         uint64 `json:"settledAt"`
	InstructionID     string `json:"instructionId"`
	EndToEndID        string `json:"endToEndId"`
	ClientReferenceID string `json:"clientReferenceId"`
	IdempotencyKey    string `json:"idempotencyKey"`
	DebtorAgent       string `json:"debtorAgent"`
	CreditorAgent     string `json:"creditorAgent"`
	SettlementRail    string `json:"settlementRail"`
	CreatedBy         string `json:"createdBy"`
	ApprovedBy        string `json:"approvedBy"`
	SettledBy         string `json:"settledBy"`
}

type TxResult struct {
	TxHash string `json:"txHash,omitempty"`
	Height string `json:"height,omitempty"`
	Raw    string `json:"raw,omitempty"`
}
