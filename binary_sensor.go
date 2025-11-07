package bthomev2

import (
	"fmt"
	"time"
)

type BinarySensor struct {
	BaseSensor
}

func NewBinarySensor(property Property) BinarySensor {
	return BinarySensor{
		BaseSensor: BaseSensor{
			Property: property,
			Type:     UINT8,
			Length:   1,
			Unit:     Boolean,
		},
	}
}

func (b BinarySensor) Parse(data []byte) (*Measurement, int, error) {
	if len(data) < b.Length {
		return nil, 0, fmt.Errorf("incomplete data for %s", b.Property)
	}
	raw := data[:b.Length]
	var value MeasurementValue = BinaryValue{Boolean: raw[0] != 0}

	return &Measurement{
		Property: b.Property,
		Value:    value,
		Unit:     b.Unit,
		Length:   b.Length,
		Type:     b.Type,
		Time:     time.Now(),
	}, b.Length, nil
}
