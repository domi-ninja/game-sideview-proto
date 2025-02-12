package shooter

import (
	"image/color"
	"math/rand/v2"
	"runtime/debug"
)

func randomColor() color.Color {
	r := byte(rand.Int()%0xC0 + 0x0F)
	g := byte(rand.Int()%0xC0 + 0x0F)
	b := byte(rand.Int()%0xC0 + 0x0F)

	return color.RGBA{r, g, b, 0xFF}
}

func Assert(test bool) {
	if !test {
		debug.PrintStack()
		panic("assertion failed, see above")
	}
}
