package types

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
