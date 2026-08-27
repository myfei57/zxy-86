package preheat

type Heater struct {
	On    bool
	Power float64
}

func (h *Heater) TurnOn() {
	h.On = true
}

func (h *Heater) TurnOff() {
	h.On = false
}

func (h *Heater) SetPower(power float64) {
	h.Power = power
}

func (h *Heater) IsOn() bool {
	return h.On
}

func (h *Heater) RampProfile(start float64, end float64, steps int) []float64 {
	if steps <= 0 {
		steps = 1
	}
	profile := make([]float64, 0, steps)
	for i := 0; i < steps; i++ {
		ratio := float64(i) / float64(steps-1)
		profile = append(profile, start+(end-start)*ratio)
	}
	return profile
}
