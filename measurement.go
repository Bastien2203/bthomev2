package bthomev2

import "time"

type Measurement struct {
	Property Property
	Length   int
	Value    MeasurementValue
	Unit     Unit
	Type     DataType
	Time     time.Time
}

type MeasurementValue interface {
	IsMeasurementValue()
}

type NumberValue struct {
	Number float64
}

func (NumberValue) IsMeasurementValue() {}

type TextValue struct {
	Text string
}

func (TextValue) IsMeasurementValue() {}

type RawValue struct {
	Raw []byte
}

func (RawValue) IsMeasurementValue() {}

type BinaryValue struct {
	Boolean bool
}

func (BinaryValue) IsMeasurementValue() {}

type EventValue struct {
	Event Event
}

func (EventValue) IsMeasurementValue() {}

func (m Measurement) Float64() (float64, bool) {
	if v, ok := m.Value.(NumberValue); ok {
		return v.Number, true
	}
	return 0, false
}

func (m Measurement) Bool() (bool, bool) {
	if v, ok := m.Value.(BinaryValue); ok {
		return v.Boolean, true
	}
	return false, false
}

func (m Measurement) String() (string, bool) {
	if v, ok := m.Value.(TextValue); ok {
		return v.Text, true
	}
	return "", false
}

func (m Measurement) Bytes() ([]byte, bool) {
	if v, ok := m.Value.(RawValue); ok {
		return v.Raw, true
	}
	return nil, false
}

func (m Measurement) Event() (Event, bool) {
	if v, ok := m.Value.(EventValue); ok {
		return v.Event, true
	}
	return "", false
}
