package cool

type Cooler struct {
	Stopped bool
}

func NewCooler() *Cooler {
	return &Cooler{}
}

func (c *Cooler) Run() {
	c.Stopped = false
}
