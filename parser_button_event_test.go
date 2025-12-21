package bthomev2

import (
	"fmt"
	"testing"
)

func buttonEventTest(t *testing.T, b byte, expected Event) {

	m := ParseSingle(t, fmt.Sprintf("403A%02X", b), SensorButtonEvent)
	v, ok := m.Event()
	if !ok {
		t.Fatalf("expected event")
	}
	AssertEvent(t, v, expected)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, SensorButtonEvent)
	AssertEqual(t, m.Type, EVENT)
}

func TestButtonEventNone(t *testing.T) {
	buttonEventTest(t, 0x00, EventButtonNone)
}

func TestButtonEventPress(t *testing.T) {
	buttonEventTest(t, 0x01, EventButtonPress)
}

func TestButtonEventDoublePress(t *testing.T) {
	buttonEventTest(t, 0x02, EventButtonDoublePress)
}

func TestButtonEventTriplePress(t *testing.T) {
	buttonEventTest(t, 0x03, EventButtonTriplePress)
}

func TestButtonEventLongPress(t *testing.T) {
	buttonEventTest(t, 0x04, EventButtonLongPress)
}

func TestButtonEventLongDoublePress(t *testing.T) {
	buttonEventTest(t, 0x05, EventButtonLongDoublePress)
}

func TestButtonEventLongTriplePress(t *testing.T) {
	buttonEventTest(t, 0x06, EventButtonLongTriplePress)
}

func TestButtonEventHoldPress(t *testing.T) {
	buttonEventTest(t, 0x80, EventButtonHoldPress)
}
