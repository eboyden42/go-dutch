package card

import (
	"testing"
)

func AssertCardEqual(t *testing.T, expected, actual *Card) {
	t.Helper()
	if expected == nil && actual != nil {
		t.Errorf("expected nil card but got non-nil instead: got '%v'", actual)
	} else if actual == nil && expected != nil {
		t.Errorf("expected non-nil card but got nil instead: expected '%v'", expected)
	}
	if actual != nil && expected != nil && *actual != *expected {
		t.Errorf("mismatch between actual and expected cards: got '%v', expected '%v'", actual, expected)
	}
}
