package eventindexer

import "context"

type IndexedEvent struct {
	ID            string            `json:"id"`
	Height        int64             `json:"height"`
	TxIndex       int               `json:"txIndex"`
	Type          string            `json:"type"`
	Attributes    map[string]string `json:"attributes"`
	PaymentID     string            `json:"paymentId,omitempty"`
	Address       string            `json:"address,omitempty"`
	ParticipantID string            `json:"participantId,omitempty"`
	BalanceID     string            `json:"balanceId,omitempty"`
}

type EventFilter struct {
	Type      string
	PaymentID string
	Address   string
	Limit     int
}

type BlockSource interface {
	LatestHeight(context.Context) (int64, error)
	BlockEvents(context.Context, int64) ([]IndexedEvent, error)
}

type EventStore interface {
	SaveEvents(context.Context, []IndexedEvent) error
	ListEvents(context.Context, EventFilter) ([]IndexedEvent, error)
	LastHeight(context.Context) (int64, error)
	SetLastHeight(context.Context, int64) error
	Count(context.Context) (int, error)
}
