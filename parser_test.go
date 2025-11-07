package bthomev2

import (
	"strings"
	"testing"
)

func TestParseAcceleration(t *testing.T) {
	m := ParseSingle(t, "40518756", SensorAcceleration)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 22.151)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorAcceleration)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseBattery(t *testing.T) {
	m := ParseSingle(t, "400161", SensorBattery)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 97)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, SensorBattery)
	AssertEqual(t, m.Type, UINT8)
}

func TestParseChannel(t *testing.T) {
	m := ParseSingle(t, "406001", SensorChannel)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, SensorChannel)
	AssertEqual(t, m.Type, UINT8)
}

func TestParseCO2(t *testing.T) {
	m := ParseSingle(t, "4012E204", SensorCO2)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1250)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorCO2)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseConductivity(t *testing.T) {
	m := ParseSingle(t, "4056E803", SensorConductivity)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1000)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorConductivity)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseCountUint8(t *testing.T) {
	m := ParseSingle(t, "400960", SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 96)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, SensorCount)
	AssertEqual(t, m.Type, UINT8)
}

func TestParseCountUint16(t *testing.T) {
	m := ParseSingle(t, "403D0960", SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 24585)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorCount)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseCountUint32(t *testing.T) {
	m := ParseSingle(t, "403E2A2C0960", SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1611213866)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, SensorCount)
	AssertEqual(t, m.Type, UINT32)
}

func TestParseCountSint8(t *testing.T) {
	m := ParseSingle(t, "4059EA", SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -22)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, SensorCount)
	AssertEqual(t, m.Type, SINT8)
}

func TestParseCountSint16(t *testing.T) {
	m := ParseSingle(t, "405AEAEA", SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -5398)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorCount)
	AssertEqual(t, m.Type, SINT16)
}

func TestParseCountSint32(t *testing.T) {
	m := ParseSingle(t, "405BEA0234EA", SensorCount)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -365690134)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, SensorCount)
	AssertEqual(t, m.Type, SINT32)
}

func TestParseCurrentUint16(t *testing.T) {
	m := ParseSingle(t, "40434E34", SensorCurrent)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 13.39)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorCurrent)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseCurrentSint16(t *testing.T) {
	m := ParseSingle(t, "405D02EA", SensorCurrent)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -5.63)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorCurrent)
	AssertEqual(t, m.Type, SINT16)
}

func TestParseDewPoint(t *testing.T) {
	m := ParseSingle(t, "4008CA06", SensorDewPoint)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 17.38)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorDewPoint)
	AssertEqual(t, m.Type, SINT16)
}

func TestParseDirection(t *testing.T) {
	m := ParseSingle(t, "405E9F8C", SensorDirection)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 359.99)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorDirection)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseDistanceMM(t *testing.T) {
	m := ParseSingle(t, "40400C00", SensorDistanceMM)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 12)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorDistanceMM)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseDistanceM(t *testing.T) {
	m := ParseSingle(t, "40414E00", SensorDistanceM)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 7.8)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorDistanceM)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseDuration(t *testing.T) {
	m := ParseSingle(t, "40422E3400", SensorDuration)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}

	AssertFloat(t, v, 13.358000)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, SensorDuration)
	AssertEqual(t, m.Type, UINT24)
}

func TestParseEnergyUint32(t *testing.T) {
	m := ParseSingle(t, "404d12138a14", SensorEnergy)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 344593.17)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, SensorEnergy)
	AssertEqual(t, m.Type, UINT32)
}

func TestParseEnergyUint24(t *testing.T) {
	m := ParseSingle(t, "400A138A14", SensorEnergy)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1346.067)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, SensorEnergy)
	AssertEqual(t, m.Type, UINT24)
}

func TestParseGasUint24(t *testing.T) {
	m := ParseSingle(t, "404B138A14", SensorGas)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1346.067)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, SensorGas)
	AssertEqual(t, m.Type, UINT24)
}

func TestParseGasUint32(t *testing.T) {
	m := ParseSingle(t, "404C41018A01", SensorGas)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 25821.505)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, SensorGas)
	AssertEqual(t, m.Type, UINT32)
}

func TestParseGyroscope(t *testing.T) {
	m := ParseSingle(t, "40528756", SensorGyroscope)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 22.151)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorGyroscope)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseHumidityUint16(t *testing.T) {
	m := ParseSingle(t, "4003BF13", SensorHumidity)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 50.55)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorHumidity)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseHumidityUint8(t *testing.T) {
	m := ParseSingle(t, "402E23", SensorHumidity)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 35)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, SensorHumidity)
	AssertEqual(t, m.Type, UINT8)
}

func TestParseIlluminance(t *testing.T) {
	m := ParseSingle(t, "4005138A14", SensorIlluminance)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 13460.67)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, SensorIlluminance)
	AssertEqual(t, m.Type, UINT24)
}

func TestParseMassKG(t *testing.T) {
	m := ParseSingle(t, "40065E1F", SensorMassKG)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 80.3)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorMassKG)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseMassLB(t *testing.T) {
	m := ParseSingle(t, "40073E1D", SensorMassLB)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 74.86)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorMassLB)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseMoistureUint16(t *testing.T) {
	m := ParseSingle(t, "4014020C", SensorMoisture)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 30.74)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorMoisture)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseMoistureUint8(t *testing.T) {
	m := ParseSingle(t, "402F23", SensorMoisture)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 35)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, SensorMoisture)
	AssertEqual(t, m.Type, UINT8)
}

func TestParsePM25(t *testing.T) {
	m := ParseSingle(t, "400D120C", SensorPM2_5)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 3090)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorPM2_5)
	AssertEqual(t, m.Type, UINT16)
}

func TestParsePM10(t *testing.T) {
	m := ParseSingle(t, "400E021C", SensorPM10)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 7170)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorPM10)
	AssertEqual(t, m.Type, UINT16)
}

func TestParsePowerUint24(t *testing.T) {
	m := ParseSingle(t, "400B021B00", SensorPower)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 69.14)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, SensorPower)
	AssertEqual(t, m.Type, UINT24)
}

func TestParsePowerSint32(t *testing.T) {
	m := ParseSingle(t, "405C02FBFFFF", SensorPower)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -12.78)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, SensorPower)
	AssertEqual(t, m.Type, SINT32)
}

func TestParsePrecipitation(t *testing.T) {
	m := ParseSingle(t, "405FA00F", SensorPrecipitation)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 400.0)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorPrecipitation)
	AssertEqual(t, m.Type, UINT16)
}

func TestParsePressure(t *testing.T) {
	m := ParseSingle(t, "4004138A01", SensorPressure)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 1008.83)
	AssertInt(t, m.Length, 3)
	AssertEqual(t, m.Property, SensorPressure)
	AssertEqual(t, m.Type, UINT24)
}

func TestParseRaw(t *testing.T) {
	m := ParseSingle(t, "40540C48656C6C6F20576F726C6421", SensorRaw)
	raw, ok := m.Bytes()
	if !ok {
		t.Fatalf("expected raw")
	}
	AssertString(t, string(raw), "Hello World!")
	AssertInt(t, m.Length, 12)
	AssertEqual(t, m.Property, SensorRaw)
	AssertEqual(t, m.Type, RAW)
}

func TestParseRotation(t *testing.T) {
	m := ParseSingle(t, "403F020C", SensorRotation)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 307.4)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorRotation)
	AssertEqual(t, m.Type, SINT16)
}

func TestParseRotational(t *testing.T) {
	m := ParseSingle(t, "4061AC0D", SensorRotational)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 3500)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorRotational)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseSpeed(t *testing.T) {
	m := ParseSingle(t, "40444E34", SensorSpeed)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 133.90)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorSpeed)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseTemperatureSint8Neg(t *testing.T) {
	m := ParseSingle(t, "4057EA", SensorTemperature)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -22)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, SensorTemperature)
	AssertEqual(t, m.Type, SINT8)
}

func TestParseTemperatureSint8Scaled(t *testing.T) {
	m := ParseSingle(t, "4058EA", SensorTemperature)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, -7.7)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, SensorTemperature)
	AssertEqual(t, m.Type, SINT8)
}

func TestParseTemperatureSINT16_01(t *testing.T) {
	m := ParseSingle(t, "40451101", SensorTemperature)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 27.3)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorTemperature)
	AssertEqual(t, m.Type, SINT16)
}

func TestParseTemperatureSINT16_02(t *testing.T) {
	m := ParseSingle(t, "4002CA09", SensorTemperature)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 25.06)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorTemperature)
	AssertEqual(t, m.Type, SINT16)
}

func TestParseText(t *testing.T) {
	m := ParseSingle(t, "40530C48656C6C6F20576F726C6421", SensorText)
	s, ok := m.String()
	if !ok {
		t.Fatalf("expected text")
	}
	AssertString(t, s, "Hello World!")
	AssertInt(t, m.Length, 12)
	AssertEqual(t, m.Property, SensorText)
	AssertEqual(t, m.Type, TEXT)
}

func TestParseTimestamp(t *testing.T) {
	// only check type & length for timestamp example
	m := ParseSingle(t, "40505d396164", SensorTimestamp)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, SensorTimestamp)
	AssertEqual(t, m.Type, UINT32)
}

func TestParseTVOC(t *testing.T) {
	m := ParseSingle(t, "40133301", SensorTVOC)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 307)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorTVOC)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseVoltageScaled(t *testing.T) {
	m := ParseSingle(t, "400C020C", SensorVoltage)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 3.074)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorVoltage)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseVoltage(t *testing.T) {
	m := ParseSingle(t, "404A020C", SensorVoltage)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 307.4)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorVoltage)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseVolumeUint32(t *testing.T) {
	m := ParseSingle(t, "404E87562A01", SensorVolume)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 19551.879)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, SensorVolume)
	AssertEqual(t, m.Type, UINT32)
}

func TestParseVolumeUint16Scaled(t *testing.T) {
	m := ParseSingle(t, "40478756", SensorVolume)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 2215.1)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorVolume)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseVolumeML(t *testing.T) {
	m := ParseSingle(t, "4048DC87", SensorVolumeML)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 34780)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorVolumeML)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseVolumeStorage(t *testing.T) {
	m := ParseSingle(t, "405587562A01", SensorVolumeStorage)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 19551.879)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, SensorVolumeStorage)
	AssertEqual(t, m.Type, UINT32)
}

func TestParseVolumeFlow(t *testing.T) {
	m := ParseSingle(t, "4049DC87", SensorVolumeFlow)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 34.780)
	AssertInt(t, m.Length, 2)
	AssertEqual(t, m.Property, SensorVolumeFlow)
	AssertEqual(t, m.Type, UINT16)
}

func TestParseUV(t *testing.T) {
	m := ParseSingle(t, "404632", SensorUV)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 5.0)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, SensorUV)
	AssertEqual(t, m.Type, UINT8)
}

func TestParseWater(t *testing.T) {
	m := ParseSingle(t, "404F87562A01", SensorWater)
	v, ok := m.Float64()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertFloat(t, v, 19551.879)
	AssertInt(t, m.Length, 4)
	AssertEqual(t, m.Property, SensorWater)
	AssertEqual(t, m.Type, UINT32)
}

func TestParseBinaryValue(t *testing.T) {
	m := ParseSingle(t, "401501", SensorBattery)
	v, ok := m.Bool()
	if !ok {
		t.Fatalf("expected float64")
	}
	AssertEqual(t, v, true)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, SensorBattery)
	AssertEqual(t, m.Type, UINT8)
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
	m := ParseSingle(t, "401501", SensorBattery) // Bool value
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

	m = ParseSingle(t, "404F87562A01", SensorWater)
	_, ok = m.Bool()
	if ok {
		t.Fatalf("must be non bool")
	}
}
