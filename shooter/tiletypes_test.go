package shooter

import (
	"testing"
)

func TestRgbaShorthand(t *testing.T) {

	color := rgba(0xaabbcc)
	if color.R != 0xaa {
		t.Fatal("R", color.R, 0xaa)
	}
	if color.G != 0xbb {
		t.Fatal("G", color.G)
	}
	if color.B != 0xcc {
		t.Fatal("B", color.B)
	}

}
