package bthomev2

var ServiceDataUUID = 0xFCD2

type DataType string

const (
	UINT8  DataType = "uint8"
	UINT16 DataType = "uint16"
	UINT32 DataType = "uint32"
	SINT8  DataType = "sint8"
	SINT16 DataType = "sint16"
	SINT32 DataType = "sint32"
	UINT24 DataType = "uint24"
	RAW    DataType = "raw"
	TEXT   DataType = "text"
	EVENT  DataType = "event"
)

type Property string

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

	// Event objects
	SensorButtonEvent Property = "button_event"
	SensorDimmerEvent Property = "dimmer_event"
)

type Unit string

const (
	MetersPerSecondSquared  Unit = "m/s²"
	Percentage              Unit = "%"
	PartsPerMillion         Unit = "ppm"
	Microsiemens            Unit = "µS/cm"
	Ampere                  Unit = "A"
	CelsiusDegree           Unit = "°C"
	Degree                  Unit = "°"
	Millimeter              Unit = "mm"
	Meter                   Unit = "m"
	Second                  Unit = "s"
	KilowattHours           Unit = "kWh"
	CubicMeter              Unit = "m³"
	DegreesPerSecond        Unit = "°/s"
	Lux                     Unit = "lux"
	Kilogram                Unit = "kg"
	Pound                   Unit = "lb"
	MicrogramsPerCubicMeter Unit = "ug/m³"
	Watt                    Unit = "W"
	Hectopascal             Unit = "hPa"
	RevolutionsPerMinute    Unit = "rpm"
	MetersPerSecond         Unit = "m/s"
	Volt                    Unit = "V"
	Liter                   Unit = "L"
	Milliliter              Unit = "mL"
	CubicMetersPerHour      Unit = "m³/hr"
	Boolean                 Unit = "boolean"
)

type Event string

const (
	EventButtonNone            Event = "none"
	EventButtonPress           Event = "press"
	EventButtonDoublePress     Event = "double_press"
	EventButtonTriplePress     Event = "triple_press"
	EventButtonLongPress       Event = "long_press"
	EventButtonLongDoublePress Event = "long_double_press"
	EventButtonLongTriplePress Event = "long_triple_press"
	EventButtonHoldPress       Event = "hold_press"
	EventDimmerNone            Event = "none"
	EventDimmerRotateLeft      Event = "rotate_left"
	EventDimmerRotateRight     Event = "rotate_right"
)
