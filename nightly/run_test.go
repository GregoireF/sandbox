package nightly

import "testing"

func TestRun(t *testing.T) {
	if Run50024185834() != 50024185834 {
		t.Fatal("wrong run")
	}
}
