package nightly

import "testing"

func TestRun(t *testing.T) {
	if Run50606897241() != 50606897241 {
		t.Fatal("wrong run")
	}
}
