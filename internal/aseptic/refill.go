package aseptic

func (t *Tank) RefillCapacity() float64 {
	return t.Capacity - t.Level
}
