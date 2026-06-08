package eventindexer

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type Server struct {
	store EventStore
}

func NewServer(store EventStore) *Server {
	return &Server{store: store}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /events", s.handleListEvents)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	lastHeight, err := s.store.LastHeight(r.Context())
	if err != nil {
		writeIndexerError(w, http.StatusInternalServerError, err)
		return
	}
	count, err := s.store.Count(r.Context())
	if err != nil {
		writeIndexerError(w, http.StatusInternalServerError, err)
		return
	}
	writeIndexerJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"lastHeight": lastHeight,
		"eventCount": count,
	})
}

func (s *Server) handleListEvents(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	events, err := s.store.ListEvents(r.Context(), EventFilter{
		Type:      r.URL.Query().Get("type"),
		PaymentID: r.URL.Query().Get("paymentId"),
		Address:   r.URL.Query().Get("address"),
		Limit:     limit,
	})
	if err != nil {
		writeIndexerError(w, http.StatusInternalServerError, err)
		return
	}
	writeIndexerJSON(w, http.StatusOK, map[string]any{"events": events})
}

func writeIndexerJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeIndexerError(w http.ResponseWriter, status int, err error) {
	writeIndexerJSON(w, status, map[string]string{"error": err.Error()})
}
