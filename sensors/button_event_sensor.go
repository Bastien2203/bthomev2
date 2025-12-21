package sensors

import (
	"fmt"
	"time"

	"github.com/Bastien2203/bthomev2/types"
)

type ButtonEventSensor struct {
	length int
}

func NewButtonEventSensor() ButtonEventSensor {
	return ButtonEventSensor{
		length: 1,
	}
}

func (b ButtonEventSensor) Parse(data []byte) (*types.Measurement, int, error) {
	if len(data) < b.length {
		return nil, 0, fmt.Errorf("incomplete data for buttton event sensor")
	}
	raw := data[:b.length]
	value, err := b.eventFromByte(raw[0])
	if err != nil {
		return nil, 0, err
	}

	return &types.Measurement{
		Property: types.SensorButtonEvent,
		Value:    types.EventValue{Event: value},
		Length:   b.length,
		Type:     types.EVENT,
		Time:     time.Now(),
	}, b.length, nil
}

func (_ ButtonEventSensor) eventFromByte(b byte) (types.Event, error) {
	var value types.Event
	switch b {
	case 0x00:
		value = types.EventButtonNone
	case 0x01:
		value = types.EventButtonPress
	case 0x02:
		value = types.EventButtonDoublePress
	case 0x03:
		value = types.EventButtonTriplePress
	case 0x04:
		value = types.EventButtonLongPress
	case 0x05:
		value = types.EventButtonLongDoublePress
	case 0x06:
		value = types.EventButtonLongTriplePress
	case 0x80:
		value = types.EventButtonHoldPress
	default:
		return types.Event(""), fmt.Errorf("unknown event value %d", b)
	}
	return value, nil
}
