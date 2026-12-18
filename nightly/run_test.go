package nightly

import "testing"

func TestRun(t *testing.T) {
	if Run50267398714() != 50267398714 {
		t.Fatal("wrong run")
	}
}
