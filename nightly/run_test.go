package nightly

import "testing"

func TestRun(t *testing.T) {
	if Run52285276287() != 52285276287 {
		t.Fatal("wrong run")
	}
}
