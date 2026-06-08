package settlementapi

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeChainClient struct {
	createCompliance func(context.Context, ComplianceAccountRequest) (TxResult, error)
	createPayment    func(context.Context, CreatePaymentRequest) (TxResult, error)
	approvePayment   func(context.Context, string, UpdatePaymentRequest) (TxResult, error)
	settlePayment    func(context.Context, string, UpdatePaymentRequest) (TxResult, error)
	getPayment       func(context.Context, string) ([]byte, error)
}

func (f fakeChainClient) CreateComplianceAccount(ctx context.Context, req ComplianceAccountRequest) (TxResult, error) {
	return f.createCompliance(ctx, req)
}

func (f fakeChainClient) CreatePayment(ctx context.Context, req CreatePaymentRequest) (TxResult, error) {
	return f.createPayment(ctx, req)
}

func (f fakeChainClient) ApprovePayment(ctx context.Context, paymentID string, req UpdatePaymentRequest) (TxResult, error) {
	return f.approvePayment(ctx, paymentID, req)
}

func (f fakeChainClient) SettlePayment(ctx context.Context, paymentID string, req UpdatePaymentRequest) (TxResult, error) {
	return f.settlePayment(ctx, paymentID, req)
}

func (f fakeChainClient) GetPayment(ctx context.Context, paymentID string) ([]byte, error) {
	return f.getPayment(ctx, paymentID)
}

func TestCreatePayment(t *testing.T) {
	handler := NewServer(fakeChainClient{
		createPayment: func(_ context.Context, req CreatePaymentRequest) (TxResult, error) {
			require.Equal(t, "PAY-001", req.PaymentID)
			return TxResult{TxHash: "abc"}, nil
		},
	}).Routes()

	body := `{"paymentId":"PAY-001","sender":"fin1sender","receiver":"fin1receiver","amount":100,"currency":"USD","metadataHash":"hash","createdAt":1}`
	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/payments", bytes.NewBufferString(body))

	handler.ServeHTTP(resp, req)

	require.Equal(t, http.StatusAccepted, resp.Code)
	require.Contains(t, resp.Body.String(), `"txHash":"abc"`)
}

func TestCreatePaymentRejectsInvalidPayload(t *testing.T) {
	handler := NewServer(fakeChainClient{}).Routes()

	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/payments", bytes.NewBufferString(`{"paymentId":"PAY-001"}`))

	handler.ServeHTTP(resp, req)

	require.Equal(t, http.StatusBadRequest, resp.Code)
	require.Contains(t, resp.Body.String(), "sender and receiver are required")
}

func TestSettlePaymentRequiresSettledAt(t *testing.T) {
	handler := NewServer(fakeChainClient{}).Routes()

	body := `{"sender":"fin1sender","receiver":"fin1receiver","amount":100,"currency":"USD","metadataHash":"hash","createdAt":1}`
	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/payments/PAY-001/settle", bytes.NewBufferString(body))

	handler.ServeHTTP(resp, req)

	require.Equal(t, http.StatusBadRequest, resp.Code)
	require.Contains(t, resp.Body.String(), "settledAt is required")
}

func TestGetPaymentReturnsRawChainJSON(t *testing.T) {
	handler := NewServer(fakeChainClient{
		getPayment: func(_ context.Context, paymentID string) ([]byte, error) {
			require.Equal(t, "PAY-001", paymentID)
			return []byte(`{"paymentRecord":{"paymentId":"PAY-001"}}`), nil
		},
	}).Routes()

	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/payments/PAY-001", nil)

	handler.ServeHTTP(resp, req)

	require.Equal(t, http.StatusOK, resp.Code)
	require.JSONEq(t, `{"paymentRecord":{"paymentId":"PAY-001"}}`, resp.Body.String())
}

func TestChainErrorMapsToBadGateway(t *testing.T) {
	handler := NewServer(fakeChainClient{
		createCompliance: func(context.Context, ComplianceAccountRequest) (TxResult, error) {
			return TxResult{}, errors.New("node unavailable")
		},
	}).Routes()

	body := `{"address":"fin1account","kycStatus":"APPROVED","riskTier":"LOW","isFrozen":false,"updatedAt":1}`
	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/compliance/accounts", bytes.NewBufferString(body))

	handler.ServeHTTP(resp, req)

	require.Equal(t, http.StatusBadGateway, resp.Code)
	require.Contains(t, resp.Body.String(), "node unavailable")
}
