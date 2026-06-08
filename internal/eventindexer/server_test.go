package eventindexer

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestServerListsEventsWithFilters(t *testing.T) {
	ctx := t.Context()
	store, err := NewFileStore(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, store.SaveEvents(ctx, []IndexedEvent{
		{
			ID:        "1-0-payment_created-PAY-001",
			Height:    1,
			Type:      "payment_created",
			PaymentID: "PAY-001",
		},
		{
			ID:        "2-0-payment_created-PAY-002",
			Height:    2,
			Type:      "payment_created",
			PaymentID: "PAY-002",
		},
	}))

	handler := NewServer(store).Routes()
	resp := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/events?paymentId=PAY-001", nil)

	handler.ServeHTTP(resp, req)

	require.Equal(t, http.StatusOK, resp.Code)
	require.Contains(t, resp.Body.String(), "PAY-001")
	require.NotContains(t, resp.Body.String(), "PAY-002")
}
