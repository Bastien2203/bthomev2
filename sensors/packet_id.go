package sensors

import (
	"fmt"
	"time"

	"github.com/Bastien2203/bthomev2/types"
)

type PacketID struct {
}

func NewPacketID() PacketID {
	return PacketID{}
}

func (p PacketID) Parse(data []byte) (*types.Measurement, int, error) {
	if len(data) < 1 {
		return nil, 0, fmt.Errorf("incomplete data for packet ID")
	}
	raw := data[:1]
	var value types.MeasurementValue = types.NumberValue{Number: float64(raw[0])}
	return &types.Measurement{
		Property: types.PacketID,
		Value:    value,
		Length:   1,
		Type:     types.UINT8,
		Time:     time.Now(),
	}, 1, nil
}
