package bthomev2

import (
	"fmt"

	"github.com/Bastien2203/bthomev2/types"
)

func ParseServiceData(payload []byte) (map[types.Property]types.Measurement, error) {
	if len(payload) < 1 {
		return nil, fmt.Errorf("empty payload")
	}

	deviceInfo := payload[0]
	encrypted := (deviceInfo & 0x01) != 0
	version := (deviceInfo >> 5) & 0x07

	if encrypted {
		return nil, fmt.Errorf("only support unencrypted")
	}

	if version != 2 {
		return nil, fmt.Errorf("only support bthome v2")
	}

	var results = map[types.Property]types.Measurement{}
	points := payload[1:]

	for len(points) > 0 {
		dataType := points[0]
		points = points[1:]

		sensor, ok := sensorRegistry[dataType]

		if !ok {
			return nil, fmt.Errorf("unknown sensor type : %x", dataType)
		}

		m, consumed, err := sensor.Parse(points)
		if err != nil {
			return nil, err
		}

		results[m.Property] = *m
		points = points[consumed:]
	}

	return results, nil
}
