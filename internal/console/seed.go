package console

import "uhtline/internal/store"

func Seed(s *store.Store) error {
	if err := s.WriteFloat("defaults/preheat_minimum", 60); err != nil {
		return err
	}
	return s.WriteFloat("defaults/sterilization_temp", 135)
}
