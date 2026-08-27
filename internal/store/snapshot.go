package store

import "sort"

type SnapshotEntry struct {
	Key  string `json:"key"`
	Data string `json:"data"`
}

type Snapshot struct {
	Version int             `json:"version"`
	Entries []SnapshotEntry `json:"entries"`
}

func (s *Store) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	keys := make([]string, 0, len(s.data))
	for key := range s.data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	entries := make([]SnapshotEntry, 0, len(keys))
	for _, key := range keys {
		entries = append(entries, SnapshotEntry{Key: key, Data: string(s.data[key])})
	}
	return Snapshot{Version: 1, Entries: entries}
}
