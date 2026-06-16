package eventindexer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var lowestHeightPattern = regexp.MustCompile(`lowest height is ([0-9]+)`)

type HeightUnavailableError struct {
	Height       int64
	LowestHeight int64
	Message      string
}

func (e HeightUnavailableError) Error() string {
	return e.Message
}

type RPCSource struct {
	baseURL string
	client  *http.Client
}

func NewRPCSource(baseURL string) *RPCSource {
	return &RPCSource{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *RPCSource) LatestHeight(ctx context.Context) (int64, error) {
	raw, err := s.get(ctx, "/status", nil)
	if err != nil {
		return 0, err
	}

	var resp struct {
		Result struct {
			SyncInfo struct {
				LatestBlockHeight string `json:"latest_block_height"`
			} `json:"sync_info"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return 0, err
	}
	if resp.Result.SyncInfo.LatestBlockHeight == "" {
		return 0, fmt.Errorf("latest block height missing from status response")
	}
	return strconv.ParseInt(resp.Result.SyncInfo.LatestBlockHeight, 10, 64)
}

func (s *RPCSource) BlockEvents(ctx context.Context, height int64) ([]IndexedEvent, error) {
	raw, err := s.get(ctx, "/block_results", url.Values{"height": []string{strconv.FormatInt(height, 10)}})
	if err != nil {
		if lowestHeight, ok := lowestAvailableHeight(err); ok {
			return nil, HeightUnavailableError{
				Height:       height,
				LowestHeight: lowestHeight,
				Message:      fmt.Sprintf("height %d is unavailable; lowest available height is %d", height, lowestHeight),
			}
		}
		return nil, err
	}
	return ParseBlockResults(height, raw)
}

func (s *RPCSource) get(ctx context.Context, path string, query url.Values) ([]byte, error) {
	endpoint := s.baseURL + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("rpc %s returned %d: %s", endpoint, resp.StatusCode, string(body))
	}
	return body, nil
}

func lowestAvailableHeight(err error) (int64, bool) {
	matches := lowestHeightPattern.FindStringSubmatch(err.Error())
	if len(matches) != 2 {
		return 0, false
	}
	height, parseErr := strconv.ParseInt(matches[1], 10, 64)
	return height, parseErr == nil
}
