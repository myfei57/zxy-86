package store

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

func (s *Store) Checksum() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	hash := sha256.New()
	keys := make([]string, 0, len(s.data))
	for key := range s.data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		hash.Write([]byte(key))
		hash.Write([]byte{0})
		hash.Write(s.data[key])
		hash.Write([]byte{0})
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func (s *Store) Verify(checksum string) bool {
	return s.Checksum() == checksum
}
