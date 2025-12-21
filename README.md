# bthomev2

`bthomev2` is a Go package to parse BTHome v2 BLE sensor data.
Only supports unencrypted payload for BTHome v2.


## Features

- Full BTHome v2 sensor parsing (unencrypted only)
- Automatic value scaling based on spec factors
- Strong typing (Text, Raw, Numeric)
- Supports numeric / raw / text and binary sensors


## Usage


```sh
go get github.com/Bastien2203/bthomev2
```

```go
package main

import (
    "fmt"
	"log"
    "github.com/Bastien2203/bthomev2"
)

func main() {
	// Example: parsing a payload with Text data
	payloadHex := "40530C48656C6C6F20576F726C6421"
	payload, err := hex.DecodeString(payloadHex)
	if err != nil {
		log.Fatal(err)
	}

	measurements, err := bthomev2.ParseServiceData(payload)
	if err != nil {
		log.Fatal(err)
	}

	m, ok := measurements[bthomev2.SensorText]
	if !ok {
		log.Fatal("SensorText not found")
	}

	if value, ok := m.String(); ok {
		fmt.Printf("Property: %s, Value: %s\n", m.Property, value)
	} // Property: text, Value: Hello World!
}

```


## Notes

- If the first byte of service data isn't `device_info`, parsing will fail (`0x40` means BTHome v2 unencrypted).
- All numeric values (uint/sint) are converted to `float64` and multiplied by the Factor.


## Payload format

The service data payload consists of one or more measurements:

1. **device_info** (1 byte)  
   Indicates version and encryption.

2. **measurement** (variable length)  
   Each measurement has:
   - **id** (1 byte) – sensor identifier  
   - **data** (N bytes) – raw sensor data (length depends on sensor type)


## Supported sensors 

### Sensor Data (https://bthome.io/format/#sensor-data)

| Id   | Factor | Length | Type   | Property            | Unit                    |
|------|--------|--------|--------|---------------------|-------------------------|
| 0x51 | 0.001  | 2      | UINT16 | SensorAcceleration  | MetersPerSecond         |
| 0x01 | 1      | 1      | UINT8  | SensorBattery       | Percentage              |
| 0x60 | 1      | 1      | UINT8  | SensorChannel       | -                       |
| 0x12 | 1      | 2      | UINT16 | SensorCO2           | PartsPerMillion         |
| 0x56 | 1      | 2      | UINT16 | SensorConductivity  | Microsiemens            |
| 0x09 | 1      | 1      | UINT8  | SensorCount         | -                       |
| 0x3D | 1      | 2      | UINT16 | SensorCount         | -                       |
| 0x3E | 1      | 4      | UINT32 | SensorCount         | -                       |
| 0x59 | 1      | 1      | SINT8  | SensorCount         | -                       |
| 0x5A | 1      | 2      | SINT16 | SensorCount         | -                       |
| 0x5B | 1      | 4      | SINT32 | SensorCount         | -                       |
| 0x43 | 0.001  | 2      | UINT16 | SensorCurrent       | Ampere                  |
| 0x5D | 0.001  | 2      | SINT16 | SensorCurrent       | Ampere                  |
| 0x08 | 0.01   | 2      | SINT16 | SensorDewPoint      | CelsiusDegree           |
| 0x5E | 0.01   | 2      | UINT16 | SensorDirection     | Degree                  |
| 0x40 | 1      | 2      | UINT16 | SensorDistanceMM    | Millimeter              |
| 0x41 | 0.1    | 2      | UINT16 | SensorDistanceM     | Meter                   |
| 0x42 | 0.001  | 3      | UINT24 | SensorDuration      | Second                  |
| 0x4D | 0.001  | 4      | UINT32 | SensorEnergy        | KilowattHours           |
| 0x0A | 0.001  | 3      | UINT24 | SensorEnergy        | KilowattHours           |
| 0x4B | 0.001  | 3      | UINT24 | SensorGas           | CubicMeter              |
| 0x4C | 0.001  | 4      | UINT32 | SensorGas           | CubicMeter              |
| 0x52 | 0.001  | 2      | UINT16 | SensorGyroscope     | DegreesPerSecond        |
| 0x03 | 0.01   | 2      | UINT16 | SensorHumidity      | Percentage              |
| 0x2E | 1      | 1      | UINT8  | SensorHumidity      | Percentage              |
| 0x05 | 0.01   | 3      | UINT24 | SensorIlluminance   | Lux                     |
| 0x06 | 0.01   | 2      | UINT16 | SensorMassKG        | Kilogram                |
| 0x07 | 0.01   | 2      | UINT16 | SensorMassLB        | Pound                   |
| 0x14 | 0.01   | 2      | UINT16 | SensorMoisture      | Percentage              |
| 0x2F | 1      | 1      | UINT8  | SensorMoisture      | Percentage              |
| 0x0D | 1      | 2      | UINT16 | SensorPM2_5         | MicrogramsPerCubicMeter |
| 0x0E | 1      | 2      | UINT16 | SensorPM10          | MicrogramsPerCubicMeter |
| 0x0B | 0.01   | 3      | UINT24 | SensorPower         | Watt                    |
| 0x5C | 0.01   | 4      | SINT32 | SensorPower         | Watt                    |
| 0x5F | 0.1    | 2      | UINT16 | SensorPrecipitation | Millimeter               |
| 0x04 | 0.01   | 3      | UINT24 | SensorPressure      | Hectopascal             |
| 0x54 | -      | -1     | RAW    | SensorRaw           | -                       |
| 0x3F | 0.1    | 2      | SINT16 | SensorRotation      | Degree                  |
| 0x61 | 1      | 2      | UINT16 | SensorRotational    | RevolutionsPerMinute    |
| 0x44 | 0.01   | 2      | UINT16 | SensorSpeed         | MetersPerSecond         |
| 0x57 | 1      | 1      | SINT8  | SensorTemperature   | CelsiusDegree           |
| 0x58 | 0.35   | 1      | SINT8  | SensorTemperature   | CelsiusDegree           |
| 0x45 | 0.1    | 2      | SINT16 | SensorTemperature   | CelsiusDegree           |
| 0x02 | 0.01   | 2      | SINT16 | SensorTemperature   | CelsiusDegree           |
| 0x53 | -      | -1     | TEXT   | SensorText          | -                       |
| 0x50 | -      | 4      | UINT32 | SensorTimestamp     | -                       |
| 0x13 | 1      | 2      | UINT16 | SensorTVOC          | MicrogramsPerCubicMeter |
| 0x0C | 0.001  | 2      | UINT16 | SensorVoltage       | Volt                    |
| 0x4A | 0.1    | 2      | UINT16 | SensorVoltage       | Volt                    |
| 0x4E | 0.001  | 4      | UINT32 | SensorVolume        | Liter                   |
| 0x47 | 0.1    | 2      | UINT16 | SensorVolume        | Liter                   |
| 0x48 | 1      | 2      | UINT16 | SensorVolumeML      | Milliliter               |
| 0x55 | 0.001  | 4      | UINT32 | SensorVolumeStorage | Liter                   |
| 0x49 | 0.001  | 2      | UINT16 | SensorVolumeFlow    | CubicMetersPerHour      |
| 0x46 | 0.1    | 1      | UINT8  | SensorUV            | -                       |
| 0x4F | 0.001  | 4      | UINT32 | SensorWater         | Liter                   |


### Binary Sensor Data  

| Id   | Property              |
|------|-----------------------|
| 0x15 | SensorBattery         |
| 0x16 | SensorBatteryCharging |
| 0x17 | SensorCarbonMonoxide  |
| 0x18 | SensorCold            |
| 0x19 | SensorConnectivity    |
| 0x1A | SensorDoor            |
| 0x1B | SensorGarageDoor      |
| 0x1C | SensorGas             |
| 0x0F | SensorGenericBoolean  |
| 0x1D | SensorHeat            |
| 0x1E | SensorLight           |
| 0x1F | SensorLock            |
| 0x20 | SensorMoisture        |
| 0x21 | SensorMotion          |
| 0x22 | SensorMoving          |
| 0x23 | SensorOccupancy       |
| 0x11 | SensorOpening         |
| 0x24 | SensorPlug            |
| 0x10 | SensorPower           |
| 0x25 | SensorPresence        |
| 0x26 | SensorProblem         |
| 0x27 | SensorRunning         |
| 0x28 | SensorSafety          |
| 0x29 | SensorSmoke           |
| 0x2A | SensorSound           |
| 0x2B | SensorTamper          |
| 0x2C | SensorVibration       |
| 0x2D | SensorWindow          |



### Misc (https://bthome.io/format/#misc-data)

| Id   | Length | Type  | Property |
|------|--------|-------|----------|
| 0x00 | 1      | UINT8 | PacketID |


### Object Events 

| Object Id   | Device Type | EventId  | EventType        |
|-------------|-------------|----------|------------------|
| 0x3A        | Button      | 0x00     | None             |
|             |             | 0x01     | press            |
|             |             | 0x02     | double_press     |
|             |             | 0x03     | triple_press     |
|             |             | 0x04     | long_press       |
|             |             | 0x05     | long_double_press|
|             |             | 0x06     | long_triple_press|
|             |             | 0x80     | hold_press         |



## Not supported (for now)

- Dimmer Events
- Device (https://bthome.io/format/#device-information)
- Encryption (https://bthome.io/format/#encryption)



## Sources

Bthome documentation : https://bthome.io/format/
