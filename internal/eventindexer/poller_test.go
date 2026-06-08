package eventindexer

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeSource struct {
	latest int64
	blocks map[int64][]IndexedEvent
}

func (f fakeSource) LatestHeight(context.Context) (int64, error) {
	return f.latest, nil
}

func (f fakeSource) BlockEvents(_ context.Context, height int64) ([]IndexedEvent, error) {
	return f.blocks[height], nil
}

func TestPollerIndexesMissingHeights(t *testing.T) {
	ctx := context.Background()
	store, err := NewFileStore(t.TempDir())
	require.NoError(t, err)

	source := fakeSource{
		latest: 3,
		blocks: map[int64][]IndexedEvent{
			2: {
				{
					ID:        "2-0-payment_created-PAY-001",
					Height:    2,
					Type:      "payment_created",
					PaymentID: "PAY-001",
				},
			},
		},
	}

	poller := NewPoller(source, store, 0, nil)
	require.NoError(t, poller.IndexOnce(ctx))

	lastHeight, err := store.LastHeight(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(3), lastHeight)

	events, err := store.ListEvents(ctx, EventFilter{PaymentID: "PAY-001"})
	require.NoError(t, err)
	require.Len(t, events, 1)
}
