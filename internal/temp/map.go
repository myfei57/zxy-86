package temp

import "sort"

type MapEntry struct {
	SensorID string `json:"sensor_id"`
	Channel  string `json:"channel"`
}

type Map struct {
	channels map[string]string
	version  int
}

func NewMap() *Map {
	return &Map{channels: map[string]string{}}
}

func (m *Map) Bind(sensorID string, channel string) {
	m.channels[sensorID] = channel
	m.version++
}

func (m *Map) Channel(sensorID string) (string, bool) {
	channel, ok := m.channels[sensorID]
	return channel, ok
}

func (m *Map) Version() int {
	return m.version
}

func (m *Map) Clone() *Map {
	clone := NewMap()
	for id, channel := range m.channels {
		clone.channels[id] = channel
	}
	clone.version = m.version
	return clone
}

func (m *Map) Replace(other *Map) {
	m.channels = map[string]string{}
	for id, channel := range other.channels {
		m.channels[id] = channel
	}
	m.version = other.version
}

func (m *Map) Entries() []MapEntry {
	ids := make([]string, 0, len(m.channels))
	for id := range m.channels {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	entries := make([]MapEntry, 0, len(ids))
	for _, id := range ids {
		entries = append(entries, MapEntry{SensorID: id, Channel: m.channels[id]})
	}
	return entries
}

func (m *Map) FindSensor(channel string) (string, bool) {
	for id, ch := range m.channels {
		if ch == channel {
			return id, true
		}
	}
	return "", false
}
