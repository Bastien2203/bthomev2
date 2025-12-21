package bthomev2

import (
	"strings"
	"testing"

	"github.com/Bastien2203/bthomev2/types"
)

func TestParseAcceleration(t *testing.T) {
	m := ParseSingle(t, "40518756", types.SensorAcceleration)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 22.151)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorAcceleration)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseBattery(t *testing.T) {
	m := ParseSingle(t, "400161", types.SensorBattery)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 97)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, types.SensorBattery)
	AssertEqual(t, m.Type, types.UINT8)
}

func TestParseChannel(t *testing.T) {
	m := ParseSingle(t, "406001", types.SensorChannel)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, types.SensorChannel)
	AssertEqual(t, m.Type, types.UINT8)
}

func TestParseCO2(t *testing.T) {
	m := ParseSingle(t, "4012E204", types.SensorCO2)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1250)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorCO2)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseConductivity(t *testing.T) {
	m := ParseSingle(t, "4056E803", types.SensorConductivity)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1000)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorConductivity)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseCountUint8(t *testing.T) {
	m := ParseSingle(t, "400960", types.SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 96)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, types.SensorCount)
	AssertEqual(t, m.Type, types.UINT8)
}

func TestParseCountUint16(t *testing.T) {
	m := ParseSingle(t, "403D0960", types.SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 24585)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorCount)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseCountUint32(t *testing.T) {
	m := ParseSingle(t, "403E2A2C0960", types.SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1611213866)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, types.SensorCount)
	AssertEqual(t, m.Type, types.UINT32)
}

func TestParseCountSint8(t *testing.T) {
	m := ParseSingle(t, "4059EA", types.SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -22)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, types.SensorCount)
	AssertEqual(t, m.Type, types.SINT8)
}

func TestParseCountSint16(t *testing.T) {
	m := ParseSingle(t, "405AEAEA", types.SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -5398)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorCount)
	AssertEqual(t, m.Type, types.SINT16)
}

func TestParseCountSint32(t *testing.T) {
	m := ParseSingle(t, "405BEA0234EA", types.SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -365690134)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, types.SensorCount)
	AssertEqual(t, m.Type, types.SINT32)
}

func TestParseCurrentUint16(t *testing.T) {
	m := ParseSingle(t, "40434E34", types.SensorCurrent)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 13.39)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorCurrent)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseCurrentSint16(t *testing.T) {
	m := ParseSingle(t, "405D02EA", types.SensorCurrent)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -5.63)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorCurrent)
	AssertEqual(t, m.Type, types.SINT16)
}

func TestParseDewPoint(t *testing.T) {
	m := ParseSingle(t, "4008CA06", types.SensorDewPoint)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 17.38)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorDewPoint)
	AssertEqual(t, m.Type, types.SINT16)
}

func TestParseDirection(t *testing.T) {
	m := ParseSingle(t, "405E9F8C", types.SensorDirection)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 359.99)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorDirection)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseDistanceMM(t *testing.T) {
	m := ParseSingle(t, "40400C00", types.SensorDistanceMM)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 12)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorDistanceMM)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseDistanceM(t *testing.T) {
	m := ParseSingle(t, "40414E00", types.SensorDistanceM)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 7.8)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorDistanceM)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseDuration(t *testing.T) {
	m := ParseSingle(t, "40422E3400", types.SensorDuration)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}

	AssertFloat(t, v, 13.358000)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, types.SensorDuration)
	AssertEqual(t, m.Type, types.UINT24)
}

func TestParseEnergyUint32(t *testing.T) {
	m := ParseSingle(t, "404d12138a14", types.SensorEnergy)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 344593.17)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, types.SensorEnergy)
	AssertEqual(t, m.Type, types.UINT32)
}

func TestParseEnergyUint24(t *testing.T) {
	m := ParseSingle(t, "400A138A14", types.SensorEnergy)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1346.067)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, types.SensorEnergy)
	AssertEqual(t, m.Type, types.UINT24)
}

func TestParseGasUint24(t *testing.T) {
	m := ParseSingle(t, "404B138A14", types.SensorGas)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1346.067)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, types.SensorGas)
	AssertEqual(t, m.Type, types.UINT24)
}

func TestParseGasUint32(t *testing.T) {
	m := ParseSingle(t, "404C41018A01", types.SensorGas)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 25821.505)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, types.SensorGas)
	AssertEqual(t, m.Type, types.UINT32)
}

func TestParseGyroscope(t *testing.T) {
	m := ParseSingle(t, "40528756", types.SensorGyroscope)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 22.151)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorGyroscope)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseHumidityUint16(t *testing.T) {
	m := ParseSingle(t, "4003BF13", types.SensorHumidity)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 50.55)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorHumidity)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseHumidityUint8(t *testing.T) {
	m := ParseSingle(t, "402E23", types.SensorHumidity)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 35)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, types.SensorHumidity)
	AssertEqual(t, m.Type, types.UINT8)
}

func TestParseIlluminance(t *testing.T) {
	m := ParseSingle(t, "4005138A14", types.SensorIlluminance)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 13460.67)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, types.SensorIlluminance)
	AssertEqual(t, m.Type, types.UINT24)
}

func TestParseMassKG(t *testing.T) {
	m := ParseSingle(t, "40065E1F", types.SensorMassKG)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 80.3)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorMassKG)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseMassLB(t *testing.T) {
	m := ParseSingle(t, "40073E1D", types.SensorMassLB)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 74.86)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorMassLB)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseMoistureUint16(t *testing.T) {
	m := ParseSingle(t, "4014020C", types.SensorMoisture)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 30.74)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorMoisture)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseMoistureUint8(t *testing.T) {
	m := ParseSingle(t, "402F23", types.SensorMoisture)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 35)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, types.SensorMoisture)
	AssertEqual(t, m.Type, types.UINT8)
}

func TestParsePM25(t *testing.T) {
	m := ParseSingle(t, "400D120C", types.SensorPM2_5)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 3090)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorPM2_5)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParsePM10(t *testing.T) {
	m := ParseSingle(t, "400E021C", types.SensorPM10)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 7170)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorPM10)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParsePowerUint24(t *testing.T) {
	m := ParseSingle(t, "400B021B00", types.SensorPower)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 69.14)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, types.SensorPower)
	AssertEqual(t, m.Type, types.UINT24)
}

func TestParsePowerSint32(t *testing.T) {
	m := ParseSingle(t, "405C02FBFFFF", types.SensorPower)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -12.78)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, types.SensorPower)
	AssertEqual(t, m.Type, types.SINT32)
}

func TestParsePrecipitation(t *testing.T) {
	m := ParseSingle(t, "405FA00F", types.SensorPrecipitation)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 400.0)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorPrecipitation)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParsePressure(t *testing.T) {
	m := ParseSingle(t, "4004138A01", types.SensorPressure)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1008.83)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, types.SensorPressure)
	AssertEqual(t, m.Type, types.UINT24)
}

func TestParseRaw(t *testing.T) {
	m := ParseSingle(t, "40540C48656C6C6F20576F726C6421", types.SensorRaw)
	raw, ok := m.Bytes()
	if !ok {
		t.Fatalf("expected raw")
	}
	AssertString(t, string(raw), "Hello World!")
	AssertInt(t, m.Length, 12)
	AssertEqual(t, m.Property, types.SensorRaw)
	AssertEqual(t, m.Type, types.RAW)
}

func TestParseRotation(t *testing.T) {
	m := ParseSingle(t, "403F020C", types.SensorRotation)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 307.4)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorRotation)
	AssertEqual(t, m.Type, types.SINT16)
}

func TestParseRotational(t *testing.T) {
	m := ParseSingle(t, "4061AC0D", types.SensorRotational)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 3500)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorRotational)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseSpeed(t *testing.T) {
	m := ParseSingle(t, "40444E34", types.SensorSpeed)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 133.90)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorSpeed)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseTemperatureSint8Neg(t *testing.T) {
	m := ParseSingle(t, "4057EA", types.SensorTemperature)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -22)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, types.SensorTemperature)
	AssertEqual(t, m.Type, types.SINT8)
}

func TestParseTemperatureSint8Scaled(t *testing.T) {
	m := ParseSingle(t, "4058EA", types.SensorTemperature)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -7.7)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, types.SensorTemperature)
	AssertEqual(t, m.Type, types.SINT8)
}

func TestParseTemperatureSINT16_01(t *testing.T) {
	m := ParseSingle(t, "40451101", types.SensorTemperature)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 27.3)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorTemperature)
	AssertEqual(t, m.Type, types.SINT16)
}

func TestParseTemperatureSINT16_02(t *testing.T) {
	m := ParseSingle(t, "4002CA09", types.SensorTemperature)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 25.06)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorTemperature)
	AssertEqual(t, m.Type, types.SINT16)
}

func TestParseText(t *testing.T) {
	m := ParseSingle(t, "40530C48656C6C6F20576F726C6421", types.SensorText)
	s, ok := m.String()
	if !ok {
		t.Fatalf("expected text")
	}
	AssertString(t, s, "Hello World!")
	AssertInt(t, m.Length, 12)
	AssertEqual(t, m.Property, types.SensorText)
	AssertEqual(t, m.Type, types.TEXT)
}

func TestParseTimestamp(t *testing.T) {
	// only check type & length for timestamp example
	m := ParseSingle(t, "40505d396164", types.SensorTimestamp)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, types.SensorTimestamp)
	AssertEqual(t, m.Type, types.UINT32)
}

func TestParseTVOC(t *testing.T) {
	m := ParseSingle(t, "40133301", types.SensorTVOC)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 307)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorTVOC)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseVoltageScaled(t *testing.T) {
	m := ParseSingle(t, "400C020C", types.SensorVoltage)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 3.074)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorVoltage)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseVoltage(t *testing.T) {
	m := ParseSingle(t, "404A020C", types.SensorVoltage)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 307.4)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorVoltage)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseVolumeUint32(t *testing.T) {
	m := ParseSingle(t, "404E87562A01", types.SensorVolume)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 19551.879)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, types.SensorVolume)
	AssertEqual(t, m.Type, types.UINT32)
}

func TestParseVolumeUint16Scaled(t *testing.T) {
	m := ParseSingle(t, "40478756", types.SensorVolume)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 2215.1)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorVolume)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseVolumeML(t *testing.T) {
	m := ParseSingle(t, "4048DC87", types.SensorVolumeML)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 34780)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorVolumeML)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseVolumeStorage(t *testing.T) {
	m := ParseSingle(t, "405587562A01", types.SensorVolumeStorage)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 19551.879)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, types.SensorVolumeStorage)
	AssertEqual(t, m.Type, types.UINT32)
}

func TestParseVolumeFlow(t *testing.T) {
	m := ParseSingle(t, "4049DC87", types.SensorVolumeFlow)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 34.780)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, types.SensorVolumeFlow)
	AssertEqual(t, m.Type, types.UINT16)
}

func TestParseUV(t *testing.T) {
	m := ParseSingle(t, "404632", types.SensorUV)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 5.0)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, types.SensorUV)
	AssertEqual(t, m.Type, types.UINT8)
}

func TestParseWater(t *testing.T) {
	m := ParseSingle(t, "404F87562A01", types.SensorWater)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 19551.879)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, types.SensorWater)
	AssertEqual(t, m.Type, types.UINT32)
}

func TestParseBinaryValue(t *testing.T) {
	m := ParseSingle(t, "401501", types.SensorBattery)
	v, ok := m.Bool()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertEqual(t, v, true)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, types.SensorBattery)
	AssertEqual(t, m.Type, types.UINT8)
}

// invalid cases ------------------------------------------------------------------------

func TestParseEmptyPayload(t *testing.T) {
	_, err := ParseServiceData([]byte{})

	if err == nil {
		t.Fatalf("expected error for empty payload, got nil")
	}

	if !strings.Contains(err.Error(), "empty payload") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseServiceData_Encrypted(t *testing.T) {
	// deviceInfo = 0x01 → LSB = 1 → encrypted = true
	payload := []byte{0x01}

	_, err := ParseServiceData(payload)
	if err == nil {
		t.Fatalf("expected error for encrypted payload, got nil")
	}

	if !strings.Contains(err.Error(), "only support unencrypted") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseServiceData_InvalidVersion(t *testing.T) {
	// deviceInfo = version = 1 (bits 5..7 → 0b001_00000 = 0x20)
	payload := []byte{0x20}

	_, err := ParseServiceData(payload)
	if err == nil {
		t.Fatalf("expected error for invalid version, got nil")
	}

	if !strings.Contains(err.Error(), "only support bthome v2") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUnknownSensorType(t *testing.T) {
	payload := []byte{0x40, 0x99}

	_, err := ParseServiceData(payload)
	if err == nil {
		t.Fatalf("expected error for unknown sensor type, got nil")
	}

	if !strings.Contains(err.Error(), "unknown sensor type :") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestInvalidDataLength(t *testing.T) {
	// When length not specified
	payload := []byte{0x40, 0x51, 0x01} // Length of 1 instead of 2

	_, err := ParseServiceData(payload)
	if err == nil {
		t.Fatalf("expected error for incomplete data, got nil")
	}

	if !strings.Contains(err.Error(), "incomplete data for") {
		t.Fatalf("unexpected error: %v", err)
	}

	payload2 := []byte{0x40, 0x51} // Length of 0 instead of 2

	_, err = ParseServiceData(payload2)
	if err == nil {
		t.Fatalf("expected error for incomplete data, got nil")
	}

	if !strings.Contains(err.Error(), "incomplete data for") {
		t.Fatalf("unexpected error: %v", err)
	}

	// When length is specified by the first byte and not respec
	payload3 := []byte{0x40, 0x53, 0x01} // Length byte is present but no data

	_, err = ParseServiceData(payload3)
	if err == nil {
		t.Fatalf("expected error for incomplete data, got nil")
	}

	if !strings.Contains(err.Error(), "incomplete data for") {
		t.Fatalf("unexpected error: %v", err)
	}

	payload4 := []byte{0x40, 0x53} // Length byte is not present but required

	_, err = ParseServiceData(payload4)
	if err == nil {
		t.Fatalf("expected error for incomplete data, got nil")
	}

	if !strings.Contains(err.Error(), "incomplete data for") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCastNonValid(t *testing.T) {
	m := ParseSingle(t, "401501", types.SensorBattery) // types.Bool value
	_, ok := m.Float64()

	if ok {
		t.Fatalf("must be non float")
	}

	_, ok = m.Bytes()
	if ok {
		t.Fatalf("must be non bytes")
	}

	_, ok = m.String()
	if ok {
		t.Fatalf("must be non string")
	}

	m = ParseSingle(t, "404F87562A01", types.SensorWater)
	_, ok = m.Bool()
	if ok {
		t.Fatalf("must be non bool")
	}
}
