package nightly

import "testing"

func TestRun(t *testing.T) {
	if Run50780999753() != 50780999753 {
		t.Fatal("wrong run")
	}
}
