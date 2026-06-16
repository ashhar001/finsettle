package eventindexer

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type fakeSource struct {
	latest int64
	blocks map[int64][]IndexedEvent
	errors map[int64]error
}

func (f fakeSource) LatestHeight(context.Context) (int64, error) {
	return f.latest, nil
}

func (f fakeSource) BlockEvents(_ context.Context, height int64) ([]IndexedEvent, error) {
	if err := f.errors[height]; err != nil {
		return nil, err
	}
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

func TestPollerSkipsPrunedHeights(t *testing.T) {
	ctx := context.Background()
	store, err := NewFileStore(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, store.SetLastHeight(ctx, 9))

	source := fakeSource{
		latest: 12,
		errors: map[int64]error{
			10: HeightUnavailableError{
				Height:       10,
				LowestHeight: 12,
				Message:      "height 10 is unavailable; lowest available height is 12",
			},
		},
		blocks: map[int64][]IndexedEvent{
			12: {
				{
					ID:        "12-0-payment_created-PAY-001",
					Height:    12,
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
	require.Equal(t, int64(12), lastHeight)

	events, err := store.ListEvents(ctx, EventFilter{PaymentID: "PAY-001"})
	require.NoError(t, err)
	require.Len(t, events, 1)
}

func TestPollerReturnsUnexpectedBlockError(t *testing.T) {
	ctx := context.Background()
	store, err := NewFileStore(t.TempDir())
	require.NoError(t, err)

	poller := NewPoller(fakeSource{
		latest: 1,
		errors: map[int64]error{1: errors.New("rpc unavailable")},
	}, store, 0, nil)

	require.ErrorContains(t, poller.IndexOnce(ctx), "rpc unavailable")
}
