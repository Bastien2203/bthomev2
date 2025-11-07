# bthomev2

`bthomev2` is a Go package to parse BTHome v2 BLE sensor data.
Only supports unencrypted payload for BTHome v2.


## Usage

```go
package main

import (
    "fmt"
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


> If the first byte of service data isnt device_info, it will throw an error 



## Supported sensors 

```go
const (
	// Misc
	PacketID Property = "packet_id"
	// Sensor data
	SensorAcceleration  Property = "acceleration"
	SensorBattery       Property = "battery"
	SensorChannel       Property = "channel"
	SensorCO2           Property = "co2"
	SensorConductivity  Property = "conductivity"
	SensorCount         Property = "count"
	SensorCurrent       Property = "current"
	SensorDewPoint      Property = "dewpoint"
	SensorDirection     Property = "direction"
	SensorDistanceMM    Property = "distance_mm"
	SensorDistanceM     Property = "distance_m"
	SensorDuration      Property = "duration"
	SensorEnergy        Property = "energy"
	SensorGas           Property = "gas"
	SensorGyroscope     Property = "gyroscope"
	SensorHumidity      Property = "humidity"
	SensorIlluminance   Property = "illuminance"
	SensorMassKG        Property = "mass_kg"
	SensorMassLB        Property = "mass_lb"
	SensorMoisture      Property = "moisture"
	SensorPM2_5         Property = "pm2_5"
	SensorPM10          Property = "pm10"
	SensorPower         Property = "power"
	SensorPrecipitation Property = "precipitation"
	SensorPressure      Property = "pressure"
	SensorRaw           Property = "raw"
	SensorRotation      Property = "rotation"
	SensorRotational    Property = "rotational"
	SensorSpeed         Property = "speed"
	SensorTemperature   Property = "temperature"
	SensorText          Property = "text"
	SensorTimestamp     Property = "timestamp"
	SensorTVOC          Property = "tvoc"
	SensorVoltage       Property = "voltage"
	SensorVolume        Property = "volume"
	SensorVolumeML      Property = "volume_ml"
	SensorVolumeStorage Property = "volume_storage"
	SensorVolumeFlow    Property = "volume_flow"
	SensorUV            Property = "UV"
	SensorWater         Property = "water"

	// Binary Sensor data
	SensorBatteryCharging Property = "battery_charging"
	SensorCarbonMonoxide  Property = "carbon_monoxide"
	SensorCold            Property = "cold"
	SensorConnectivity    Property = "connectivity"
	SensorDoor            Property = "door"
	SensorGarageDoor      Property = "garage_door"
	SensorGenericBoolean  Property = "generic_boolean"
	SensorHeat            Property = "heat"
	SensorLight           Property = "light"
	SensorLock            Property = "lock"
	SensorMotion          Property = "motion"
	SensorMoving          Property = "moving"
	SensorOccupancy       Property = "occupancy"
	SensorOpening         Property = "opening"
	SensorPlug            Property = "plug"
	SensorPresence        Property = "presence"
	SensorProblem         Property = "problem"
	SensorRunning         Property = "running"
	SensorSafety          Property = "safety"
	SensorSmoke           Property = "smoke"
	SensorSound           Property = "sound"
	SensorTamper          Property = "tamper"
	SensorVibration       Property = "vibration"
	SensorWindow          Property = "window"
)
```


## Not supported (for now)

- Events
- Device
- Encryption



## Sources

Bthome documentation : https://bthome.io/format/
