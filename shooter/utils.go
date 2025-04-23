package shooter

import (
	"image/color"
	"math/rand/v2"
)

func randomColor(scale int) color.RGBA {
	r := byte(rand.Int()%scale + 0x0F)
	g := byte(rand.Int()%scale + 0x0F)
	b := byte(rand.Int()%scale + 0x0F)

	return color.RGBA{r, g, b, 0xFF}
}

func Assert(test bool) {
	if !test {
		panic("assertion failed")
	}
}
