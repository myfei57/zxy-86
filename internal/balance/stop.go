package balance

import "errors"

var ErrFeederMissing = errors.New("balance feeder missing")

func (t *Tank) StopFeed(feeder *Feeder) error {
	if feeder == nil {
		return ErrFeederMissing
	}
	feeder.Stop()
	return nil
}
