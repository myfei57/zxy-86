package ns

type Event struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Message string `json:"message"`
}

func NewEvent(kind string, message string) Event {
	return Event{ID: NewID(), Kind: kind, Message: message}
}
