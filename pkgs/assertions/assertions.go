package assertions

import (
	"testing"
)

func AssertErrorEqual(t *testing.T, expected, actual error) {
	t.Helper()
	if expected == nil && actual != nil {
		t.Errorf("expected nil error but got non-nil instead: got '%v'", actual)
	} else if actual == nil && expected != nil {
		t.Errorf("expected non-nil error but got nil instead: expected '%v'", expected)
	}
	if actual != nil && expected != nil && actual.Error() != expected.Error() {
		t.Errorf("unexpected error: got '%v', expected '%v'", actual, expected)
	}
}

func AssertStringEqual(t *testing.T, expected, actual string) {
	t.Helper()
	if expected != actual {
		t.Errorf("mismatched strings: got '%s', expected '%s'", actual, expected)
	}
}
