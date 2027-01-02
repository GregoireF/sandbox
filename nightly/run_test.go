package nightly

import "testing"

func TestRun(t *testing.T) {
	if Run53283869756() != 53283869756 {
		t.Fatal("wrong run")
	}
}
