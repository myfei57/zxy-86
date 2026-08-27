package uht

func (s *Sterilizer) SetTarget(target float64) {
	s.Target = target
}

func (s *Sterilizer) TargetValue() float64 {
	return s.Target
}
