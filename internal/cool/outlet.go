package cool

func (c *Cooler) OutletOpen() bool {
	return !c.Stopped
}
