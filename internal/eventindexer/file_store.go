package eventindexer

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type FileStore struct {
	mu         sync.RWMutex
	eventsPath string
	statePath  string
	events     []IndexedEvent
	seen       map[string]bool
	lastHeight int64
}

func NewFileStore(dir string) (*FileStore, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	store := &FileStore{
		eventsPath: filepath.Join(dir, "events.jsonl"),
		statePath:  filepath.Join(dir, "state.json"),
		seen:       make(map[string]bool),
	}
	if err := store.loadEvents(); err != nil {
		return nil, err
	}
	if err := store.loadState(); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *FileStore) SaveEvents(_ context.Context, events []IndexedEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.OpenFile(s.eventsPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	for _, event := range events {
		if event.ID == "" || s.seen[event.ID] {
			continue
		}
		if err := encoder.Encode(event); err != nil {
			return err
		}
		s.seen[event.ID] = true
		s.events = append(s.events, event)
	}
	return nil
}

func (s *FileStore) ListEvents(_ context.Context, filter EventFilter) ([]IndexedEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}

	out := make([]IndexedEvent, 0, limit)
	for i := len(s.events) - 1; i >= 0 && len(out) < limit; i-- {
		event := s.events[i]
		if filter.Type != "" && event.Type != filter.Type {
			continue
		}
		if filter.PaymentID != "" && event.PaymentID != filter.PaymentID {
			continue
		}
		if filter.Address != "" && event.Address != filter.Address {
			continue
		}
		out = append(out, event)
	}
	return out, nil
}

func (s *FileStore) LastHeight(_ context.Context) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastHeight, nil
}

func (s *FileStore) SetLastHeight(_ context.Context, height int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if height < s.lastHeight {
		return nil
	}
	s.lastHeight = height
	raw, err := json.MarshalIndent(map[string]int64{"lastHeight": height}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.statePath, raw, 0o644)
}

func (s *FileStore) Count(_ context.Context) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.events), nil
}

func (s *FileStore) loadEvents() error {
	file, err := os.Open(s.eventsPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var event IndexedEvent
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return err
		}
		if event.ID == "" || s.seen[event.ID] {
			continue
		}
		s.seen[event.ID] = true
		s.events = append(s.events, event)
	}
	return scanner.Err()
}

func (s *FileStore) loadState() error {
	raw, err := os.ReadFile(s.statePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}

	var state struct {
		LastHeight int64 `json:"lastHeight"`
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		return err
	}
	s.lastHeight = state.LastHeight
	return nil
}
