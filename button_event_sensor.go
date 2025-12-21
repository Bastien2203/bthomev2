package bthomev2

import (
	"fmt"
	"time"
)

type ButtonEventSensor struct {
	length int
}

func NewButtonEventSensor() ButtonEventSensor {
	return ButtonEventSensor{
		length: 1,
	}
}

func (b ButtonEventSensor) Parse(data []byte) (*Measurement, int, error) {
	if len(data) < b.length {
		return nil, 0, fmt.Errorf("incomplete data for buttton event sensor")
	}
	raw := data[:b.length]
	value, err := b.eventFromByte(raw[0])
	if err != nil {
		return nil, 0, err
	}

	return &Measurement{
		Property: SensorButtonEvent,
		Value:    EventValue{Event: value},
		Length:   b.length,
		Type:     EVENT,
		Time:     time.Now(),
	}, b.length, nil
}

func (_ ButtonEventSensor) eventFromByte(b byte) (Event, error) {
	var value Event
	switch b {
	case 0x00:
		value = EventButtonNone
	case 0x01:
		value = EventButtonPress
	case 0x02:
		value = EventButtonDoublePress
	case 0x03:
		value = EventButtonTriplePress
	case 0x04:
		value = EventButtonLongPress
	case 0x05:
		value = EventButtonLongDoublePress
	case 0x06:
		value = EventButtonLongTriplePress
	case 0x80:
		value = EventButtonHoldPress
	default:
		return Event(""), fmt.Errorf("unknown event value %d", b)
	}
	return value, nil
}
