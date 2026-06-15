package eventindexer

import (
	"encoding/json"
	"fmt"
	"strconv"
)

var trackedEventTypes = map[string]bool{
	"payment_created":            true,
	"payment_updated":            true,
	"payment_deleted":            true,
	"compliance_account_created": true,
	"compliance_account_updated": true,
	"compliance_account_deleted": true,
	"participant_registered":     true,
	"participant_updated":        true,
	"participant_suspended":      true,
	"participant_deleted":        true,
	"deposit_issued":             true,
	"deposit_redeemed":           true,
	"deposit_locked":             true,
	"deposit_released":           true,
	"deposit_settled":            true,
	"deposit_deleted":            true,
}

type blockResultsResponse struct {
	Result struct {
		Height     string `json:"height"`
		TxResults  []txResultJSON
		TxsResults []txResultJSON `json:"txs_results"`
	} `json:"result"`
}

type txResultJSON struct {
	Code   uint32      `json:"code"`
	Events []eventJSON `json:"events"`
}

type eventJSON struct {
	Type       string          `json:"type"`
	Attributes []attributeJSON `json:"attributes"`
}

type attributeJSON struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func ParseBlockResults(height int64, raw []byte) ([]IndexedEvent, error) {
	var resp blockResultsResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	if resp.Result.Height != "" {
		parsedHeight, err := strconv.ParseInt(resp.Result.Height, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("parse response height: %w", err)
		}
		height = parsedHeight
	}

	txResults := resp.Result.TxsResults
	if len(txResults) == 0 {
		txResults = resp.Result.TxResults
	}

	events := make([]IndexedEvent, 0)
	for txIndex, tx := range txResults {
		if tx.Code != 0 {
			continue
		}
		for _, event := range tx.Events {
			if !trackedEventTypes[event.Type] {
				continue
			}
			attrs := make(map[string]string, len(event.Attributes))
			for _, attr := range event.Attributes {
				attrs[attr.Key] = attr.Value
			}

			indexed := IndexedEvent{
				ID:            eventID(height, txIndex, event.Type, attrs),
				Height:        height,
				TxIndex:       txIndex,
				Type:          event.Type,
				Attributes:    attrs,
				PaymentID:     attrs["payment_id"],
				Address:       attrs["address"],
				ParticipantID: attrs["participant_id"],
				BalanceID:     attrs["balance_id"],
			}
			if indexed.Address == "" {
				indexed.Address = attrs["owner"]
			}
			events = append(events, indexed)
		}
	}

	return events, nil
}

func eventID(height int64, txIndex int, eventType string, attrs map[string]string) string {
	businessID := attrs["payment_id"]
	if businessID == "" {
		businessID = attrs["balance_id"]
	}
	if businessID == "" {
		businessID = attrs["participant_id"]
	}
	if businessID == "" {
		businessID = attrs["address"]
	}
	if businessID == "" {
		businessID = attrs["owner"]
	}
	return fmt.Sprintf("%d-%d-%s-%s", height, txIndex, eventType, businessID)
}
