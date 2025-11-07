package bthomev2

import (
	"encoding/binary"
	"fmt"
	"time"
)

type Sensor interface {
	Parse([]byte) (*Measurement, int, error)
}

type BaseSensor struct {
	Property Property
	Factor   float64
	Type     DataType
	Length   int
	Unit     Unit
}

func (s BaseSensor) Parse(data []byte) (*Measurement, int, error) {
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

	return &Measurement{
		Property: s.Property,
		Value:    value,
		Unit:     s.Unit,
		Length:   length,
		Time:     time.Now(),
		Type:     s.Type,
	}, consumed, nil
}

func (s BaseSensor) valueFromRaw(raw []byte) (MeasurementValue, error) {
	var value MeasurementValue
	switch s.Type {
	case UINT8:
		value = NumberValue{float64(raw[0]) * s.Factor}

	case UINT16:
		value = NumberValue{float64(binary.LittleEndian.Uint16(raw)) * s.Factor}

	case UINT32:
		value = NumberValue{float64(binary.LittleEndian.Uint32(raw)) * s.Factor}

	case SINT8:
		value = NumberValue{float64(int8(raw[0])) * s.Factor}

	case SINT16:
		value = NumberValue{float64(int16(binary.LittleEndian.Uint16(raw))) * s.Factor}

	case SINT32:
		value = NumberValue{float64(int32(binary.LittleEndian.Uint32(raw))) * s.Factor}

	case UINT24:
		if len(raw) != 3 {
			return nil, fmt.Errorf("invalid uint24 length")
		}
		// 24-bit little endian → uint32
		value = NumberValue{float64(uint32(raw[0])|uint32(raw[1])<<8|uint32(raw[2])<<16) * s.Factor}

	case RAW:
		value = RawValue{append([]byte(nil), raw...)}

	case TEXT:
		value = TextValue{string(raw)}

	default:
		return nil, fmt.Errorf("unsupported type %s", s.Type)
	}
	return value, nil
}
