package shooter

import (
	"image/color"
	"log"
	"math/rand/v2"
	"runtime/debug"
)

func randomColor(scale int) color.RGBA {
	r := byte(rand.Int()%scale + 0x0F)
	g := byte(rand.Int()%scale + 0x0F)
	b := byte(rand.Int()%scale + 0x0F)

	return color.RGBA{r, g, b, 0xFF}
}

func (g *Game) AssertStop(test bool) {
	if !test {
		log.Println("stopped by assertion failure")
		debug.PrintStack()
		g.stopped = true
	}
}

func Assert(test bool) {
	if !test {
		panic("assertion failed, comment: ")
	}
}

func jumpHeight(vy float64) float64 {
	Assert(vy > 0)
	h := 0.
	for vy > 0 {
		h += vy
		vy += gravity
	}
	return h
}
