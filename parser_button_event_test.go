package bthomev2

import (
	"fmt"
	"testing"

	"github.com/Bastien2203/bthomev2/types"
)

func buttonEventTest(t *testing.T, b byte, expected types.Event) {

	m := ParseSingle(t, fmt.Sprintf("403A%02X", b), types.SensorButtonEvent)
	v, ok := m.Event()
	if !ok {
		t.Fatalf("expected event")
	}
	AssertEvent(t, v, expected)
	AssertInt(t, m.Length, 1)
	AssertEqual(t, m.Property, types.SensorButtonEvent)
	AssertEqual(t, m.Type, types.EVENT)
}

func TestButtonEventNone(t *testing.T) {
	buttonEventTest(t, 0x00, types.EventButtonNone)
}

func TestButtonEventPress(t *testing.T) {
	buttonEventTest(t, 0x01, types.EventButtonPress)
}

func TestButtonEventDoublePress(t *testing.T) {
	buttonEventTest(t, 0x02, types.EventButtonDoublePress)
}

func TestButtonEventTriplePress(t *testing.T) {
	buttonEventTest(t, 0x03, types.EventButtonTriplePress)
}

func TestButtonEventLongPress(t *testing.T) {
	buttonEventTest(t, 0x04, types.EventButtonLongPress)
}

func TestButtonEventLongDoublePress(t *testing.T) {
	buttonEventTest(t, 0x05, types.EventButtonLongDoublePress)
}

func TestButtonEventLongTriplePress(t *testing.T) {
	buttonEventTest(t, 0x06, types.EventButtonLongTriplePress)
}

func TestButtonEventHoldPress(t *testing.T) {
	buttonEventTest(t, 0x80, types.EventButtonHoldPress)
}
