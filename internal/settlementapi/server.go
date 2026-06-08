package settlementapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type ChainClient interface {
	CreateComplianceAccount(context.Context, ComplianceAccountRequest) (TxResult, error)
	CreatePayment(context.Context, CreatePaymentRequest) (TxResult, error)
	ApprovePayment(context.Context, string, UpdatePaymentRequest) (TxResult, error)
	SettlePayment(context.Context, string, UpdatePaymentRequest) (TxResult, error)
	GetPayment(context.Context, string) ([]byte, error)
}

type Server struct {
	chain ChainClient
}

func NewServer(chain ChainClient) *Server {
	return &Server{chain: chain}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /compliance/accounts", s.handleCreateComplianceAccount)
	mux.HandleFunc("POST /payments", s.handleCreatePayment)
	mux.HandleFunc("GET /payments/", s.handleGetPayment)
	mux.HandleFunc("POST /payments/", s.handlePaymentAction)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleCreateComplianceAccount(w http.ResponseWriter, r *http.Request) {
	var req ComplianceAccountRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.Address == "" || req.KYCStatus == "" || req.RiskTier == "" {
		writeError(w, http.StatusBadRequest, errors.New("address, kycStatus and riskTier are required"))
		return
	}

	result, err := s.chain.CreateComplianceAccount(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) handleCreatePayment(w http.ResponseWriter, r *http.Request) {
	var req CreatePaymentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := validateCreatePayment(req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	result, err := s.chain.CreatePayment(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusAccepted, result)
}

func (s *Server) handleGetPayment(w http.ResponseWriter, r *http.Request) {
	paymentID, action, ok := splitPaymentPath(r.URL.Path)
	if !ok || action != "" {
		writeError(w, http.StatusNotFound, errors.New("payment endpoint not found"))
		return
	}

	raw, err := s.chain.GetPayment(r.Context(), paymentID)
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (s *Server) handlePaymentAction(w http.ResponseWriter, r *http.Request) {
	paymentID, action, ok := splitPaymentPath(r.URL.Path)
	if !ok {
		writeError(w, http.StatusNotFound, errors.New("payment endpoint not found"))
		return
	}

	var req UpdatePaymentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if err := validateUpdatePayment(req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	var (
		result TxResult
		err    error
	)
	switch action {
	case "approve":
		result, err = s.chain.ApprovePayment(r.Context(), paymentID, req)
	case "settle":
		if req.SettledAt == 0 {
			writeError(w, http.StatusBadRequest, errors.New("settledAt is required for settlement"))
			return
		}
		result, err = s.chain.SettlePayment(r.Context(), paymentID, req)
	default:
		writeError(w, http.StatusNotFound, errors.New("unsupported payment action"))
		return
	}
	if err != nil {
		writeError(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusAccepted, result)
}

func splitPaymentPath(path string) (paymentID string, action string, ok bool) {
	rest := strings.TrimPrefix(path, "/payments/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 1 && parts[0] != "" {
		return parts[0], "", true
	}
	if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
		return parts[0], parts[1], true
	}
	return "", "", false
}

func validateCreatePayment(req CreatePaymentRequest) error {
	if req.PaymentID == "" || req.Sender == "" || req.Receiver == "" {
		return errors.New("paymentId, sender and receiver are required")
	}
	if req.Amount == 0 {
		return errors.New("amount must be greater than zero")
	}
	if req.Currency == "" {
		return errors.New("currency is required")
	}
	return nil
}

func validateUpdatePayment(req UpdatePaymentRequest) error {
	if req.Sender == "" || req.Receiver == "" {
		return errors.New("sender and receiver are required")
	}
	if req.Amount == 0 {
		return errors.New("amount must be greater than zero")
	}
	if req.Currency == "" {
		return errors.New("currency is required")
	}
	return nil
}

func decodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
