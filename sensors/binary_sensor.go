package sensors

import (
	"fmt"
	"time"

	"github.com/Bastien2203/bthomev2/types"
)

type BinarySensor struct {
	Property types.Property
}

func NewBinarySensor(property types.Property) BinarySensor {
	return BinarySensor{
		Property: property,
	}
}

func (b BinarySensor) Parse(data []byte) (*types.Measurement, int, error) {
	if len(data) < 1 {
		return nil, 0, fmt.Errorf("incomplete data for property %s", b.Property)
	}
	raw := data[:1]
	var value types.MeasurementValue = types.BinaryValue{Boolean: raw[0] != 0}
	return &types.Measurement{
		Property: b.Property,
		Value:    value,
		Unit:     types.Boolean,
		Length:   1,
		Type:     types.UINT8,
		Time:     time.Now(),
	}, 1, nil
}
