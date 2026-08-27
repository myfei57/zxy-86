package store

import "fmt"

func (s *Store) Append(key string, value float64) error {
	seq := 0
	for {
		historyKey := fmt.Sprintf("%s#%06d", key, seq)
		if _, ok := s.ReadFloat(historyKey); !ok {
			return s.WriteFloat(historyKey, value)
		}
		seq++
	}
}

func (s *Store) History(prefix string, limit int) []float64 {
	keys := s.List(prefix + "#")
	values := make([]float64, 0, len(keys))
	for _, key := range keys {
		value, ok := s.ReadFloat(key)
		if ok {
			values = append(values, value)
			if limit > 0 && len(values) >= limit {
				break
			}
		}
	}
	return values
}
