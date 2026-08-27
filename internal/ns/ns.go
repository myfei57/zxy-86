package ns

type PlantState int

const (
	StateIdle PlantState = iota
	StateHeating
	StateSterilizing
	StateStopping
)

func (s PlantState) String() string {
	switch s {
	case StateHeating:
		return "heating"
	case StateSterilizing:
		return "sterilizing"
	case StateStopping:
		return "stopping"
	default:
		return "idle"
	}
}
