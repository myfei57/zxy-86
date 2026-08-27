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
	// A swapped-in sensor replaces the previously mapped one: the hold tube
	// only carries the live sensor after the swap.
	fresh := temp.NewMap()
	fresh.Bind(sensor.ID, channel)
	// Push the refreshed map back onto the hold tube. Without this the tube
	// keeps reading the old sensor/channel, so the displayed/judged
	// temperature describes the stale position and disagrees with the actual
	// sterilization effect at the live sensor.
	holder.RefreshMap(fresh)
	s.MapVersion = fresh.Version()
	return nil
}
