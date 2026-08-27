package intake

type Screen struct {
	Blocked bool
}

func (s *Screen) Clean() {
	s.Blocked = false
}

func (s *Screen) Block() {
	s.Blocked = true
}
