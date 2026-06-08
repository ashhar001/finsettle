package settlementapi

type ComplianceAccountRequest struct {
	Address   string `json:"address"`
	KYCStatus string `json:"kycStatus"`
	RiskTier  string `json:"riskTier"`
	IsFrozen  bool   `json:"isFrozen"`
	UpdatedAt uint64 `json:"updatedAt"`
}

type CreatePaymentRequest struct {
	PaymentID    string `json:"paymentId"`
	Sender       string `json:"sender"`
	Receiver     string `json:"receiver"`
	Amount       uint64 `json:"amount"`
	Currency     string `json:"currency"`
	MetadataHash string `json:"metadataHash"`
	CreatedAt    uint64 `json:"createdAt"`
}

type UpdatePaymentRequest struct {
	Sender       string `json:"sender"`
	Receiver     string `json:"receiver"`
	Amount       uint64 `json:"amount"`
	Currency     string `json:"currency"`
	MetadataHash string `json:"metadataHash"`
	CreatedAt    uint64 `json:"createdAt"`
	SettledAt    uint64 `json:"settledAt"`
}

type TxResult struct {
	TxHash string `json:"txHash,omitempty"`
	Raw    string `json:"raw,omitempty"`
}
