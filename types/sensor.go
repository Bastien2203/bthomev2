package types

type Sensor interface {
	Parse([]byte) (*Measurement, int, error)
}
