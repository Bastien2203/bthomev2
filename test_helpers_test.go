package bthomev2

import (
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/Bastien2203/bthomev2/types"
)

func HexString(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

func ParseSingle(t *testing.T, payload string, property types.Property) types.Measurement {
	t.Helper()

	b := HexString(payload)
	r, err := ParseServiceData(b)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}

	if len(r) != 1 {
		t.Fatalf("expected 1 measurement, got %d", len(r))
	}

	m, ok := r[property]
	if !ok {
		t.Fatalf("expected property %s not found", property)
	}

	return m
}

func AssertString(t *testing.T, got string, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("expected '%s', got '%s'", want, got)
	}
}

func AssertFloat(t *testing.T, got float64, want float64) {
	t.Helper()
	if fmt.Sprintf("%f", got) != fmt.Sprintf("%f", want) {
		t.Fatalf("expected '%f', got '%f'", want, got)
	}
}

func AssertEvent(t *testing.T, got types.Event, want types.Event) {
	t.Helper()
	if got != want {
		t.Fatalf("expected '%s', got '%s'", want, got)
	}
}

func AssertInt(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Fatalf("expected %d, got %d", want, got)
	}
}

func AssertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("expected %v, got %v", want, got)
	}
}
