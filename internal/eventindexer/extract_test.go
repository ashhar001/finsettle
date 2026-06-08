package eventindexer

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseBlockResultsExtractsTrackedEvents(t *testing.T) {
	raw := []byte(`{
		"result": {
			"height": "12",
			"txs_results": [
				{
					"code": 0,
					"events": [
						{"type":"message","attributes":[{"key":"action","value":"noop"}]},
						{"type":"payment_created","attributes":[
							{"key":"payment_id","value":"PAY-001"},
							{"key":"sender","value":"fin1sender"},
							{"key":"receiver","value":"fin1receiver"},
							{"key":"amount","value":"100"},
							{"key":"status","value":"CREATED"}
						]}
					]
				}
			]
		}
	}`)

	events, err := ParseBlockResults(0, raw)

	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, int64(12), events[0].Height)
	require.Equal(t, "payment_created", events[0].Type)
	require.Equal(t, "PAY-001", events[0].PaymentID)
	require.Equal(t, "100", events[0].Attributes["amount"])
}

func TestParseBlockResultsSkipsFailedTransactions(t *testing.T) {
	raw := []byte(`{
		"result": {
			"height": "13",
			"txs_results": [
				{
					"code": 5,
					"events": [
						{"type":"payment_created","attributes":[{"key":"payment_id","value":"PAY-002"}]}
					]
				}
			]
		}
	}`)

	events, err := ParseBlockResults(0, raw)

	require.NoError(t, err)
	require.Empty(t, events)
}
