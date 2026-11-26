package persistance

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// StateStore remembers each vehicle's live-location message id, so after a
// restart we keep moving the same pin instead of posting a new one.
type StateStore struct {
	mu   sync.Mutex
	path string
	ids  map[string]int // vehicle name -> telegram message id
}

func NewStateStore(path string) (*StateStore, error) {
	s := &StateStore{path: path, ids: map[string]int{}}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read state file: %w", err)
	}
	if len(b) > 0 {
		if err := json.Unmarshal(b, &s.ids); err != nil {
			return nil, fmt.Errorf("parse state file %s: %w", path, err)
		}
	}
	return s, nil
}

func (s *StateStore) MessageID(vehicle string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ids[vehicle]
}

func (s *StateStore) SetMessageID(vehicle string, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ids[vehicle] = id

	b, err := json.MarshalIndent(s.ids, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("create state dir: %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return fmt.Errorf("write state: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("replace state file: %w", err)
	}
	return nil
}
