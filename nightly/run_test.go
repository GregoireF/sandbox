package nightly

import "testing"

func TestRun(t *testing.T) {
	if Run50469250086() != 50469250086 {
		t.Fatal("wrong run")
	}
}
