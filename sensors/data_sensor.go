package sensors

import (
	"encoding/binary"
	"fmt"
	"time"

	"github.com/Bastien2203/bthomev2/types"
)

type DataSensor struct {
	Property types.Property
	Factor   float64
	Type     types.DataType
	Length   int
	Unit     types.Unit
}

func (s DataSensor) Parse(data []byte) (*types.Measurement, int, error) {
	var length int
	var consumed int
	if s.Length == -1 {
		if len(data) < 1 {
			return nil, 0, fmt.Errorf("incomplete data for %s", s.Property)
		}

		length = int(data[0])

		if len(data)-1 < length {
			return nil, 0, fmt.Errorf("incomplete data for %s", s.Property)
		}
		consumed = length + 1
		data = data[1:]
	} else {
		length = s.Length
		if len(data) < length {
			return nil, 0, fmt.Errorf("incomplete data for %s", s.Property)
		}
		consumed = length
	}

	raw := data[:length]
	value, err := s.valueFromRaw(raw)
	if err != nil {
		return nil, 0, err
	}

	return &types.Measurement{
		Property: s.Property,
		Value:    value,
		Unit:     s.Unit,
		Length:   length,
		Time:     time.Now(),
		Type:     s.Type,
	}, consumed, nil
}

func (s DataSensor) valueFromRaw(raw []byte) (types.MeasurementValue, error) {
	var value types.MeasurementValue
	switch s.Type {
	case types.UINT8:
		value = types.NumberValue{Number: float64(raw[0]) * s.Factor}

	case types.UINT16:
		value = types.NumberValue{Number: float64(binary.LittleEndian.Uint16(raw)) * s.Factor}

	case types.UINT32:
		value = types.NumberValue{Number: float64(binary.LittleEndian.Uint32(raw)) * s.Factor}

	case types.SINT8:
		value = types.NumberValue{Number: float64(int8(raw[0])) * s.Factor}

	case types.SINT16:
		value = types.NumberValue{Number: float64(int16(binary.LittleEndian.Uint16(raw))) * s.Factor}

	case types.SINT32:
		value = types.NumberValue{Number: float64(int32(binary.LittleEndian.Uint32(raw))) * s.Factor}

	case types.UINT24:
		if len(raw) != 3 {
			return nil, fmt.Errorf("invalid uint24 length")
		}
		// 24-bit little endian → uint32
		value = types.NumberValue{Number: float64(uint32(raw[0])|uint32(raw[1])<<8|uint32(raw[2])<<16) * s.Factor}

	case types.RAW:
		value = types.RawValue{Raw: append([]byte(nil), raw...)}

	case types.TEXT:
		value = types.TextValue{Text: string(raw)}

	default:
		return nil, fmt.Errorf("unsupported type %s", s.Type)
	}
	return value, nil
}
