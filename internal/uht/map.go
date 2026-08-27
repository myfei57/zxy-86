package uht

import (
	"errors"

	"uhtline/internal/hold"
	"uhtline/internal/temp"
)

func (s *Sterilizer) SensorSwap(holder *hold.Tube, sensor *temp.Sensor, channel string) error {
	if holder == nil || sensor == nil {
		return errors.New("missing hold tube or sensor")
	}
	fresh := temp.NewMap()
	fresh.Bind(sensor.ID, channel)
	holder.RefreshMap(fresh)
	s.MapVersion = fresh.Version()
	return nil
}
