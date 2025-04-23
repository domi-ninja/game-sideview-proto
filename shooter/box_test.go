package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"testing"
)

func TestBasics(t *testing.T) {
	b := NewBox(
		vector2.Vector2{1, 2},
		vector2.Vector2{3, 4},
		*rgba(0xff1122),
		1,
	)

	if b.End().X != 2.5 {
		t.Fatal(b.End(), " unexpected")
	}

	if b.End().Y != 4. {
		t.Fatal(b.End(), " unexpected")
	}
}

func TestOverlapsInside(t *testing.T) {

	b1 := NewBox(
		vector2.Vector2{
			0, 0,
		},
		vector2.Vector2{2, 2},
		*rgba(0xff00ff),
		1,
	)

	b2 := NewBox(
		vector2.Vector2{
			0.5, 0.5,
		},
		vector2.Vector2{0.5, 0.5},
		*rgba(0xff00ff),
		1,
	)

	if o := b1.Overlaps(b2); !o {
		t.Fatal(b1, " should overlap ", b2)
	}

	if o := b2.Overlaps(b1); !o {
		t.Fatal(b2, " should overlap ", b1)
	}
}
