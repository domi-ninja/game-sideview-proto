package shooter

import (
	"math/rand/v2"
)

type Level struct {
	width, height int
	noise         []float64
}

const BoxSize = 10

func NewLevel(width, height int) *Level {
	l := &Level{
		width:  width,
		height: height,
	}

	return l
}

func (l *Level) Pos(x, y int) int {
	return x + l.width*y
}

func (l *Level) Noise() []float64 {
	level := make([]float64, l.width*l.height)
	for i := range level {
		level[i] = rand.Float64()
	}

	l.noise = level
	return level
}

func (l *Level) Boxes() []Box {
	boxes := make([]Box, 0)

	for x := 0; x < l.width; x++ {
		for y := 0; y < l.height; y++ {
			if l.noise[l.Pos(x, y)] > 0.5 {
				boxes = append(boxes, Box{
					float64(x) * BoxSize,
					float64(y) * BoxSize,
				})
			}
		}
	}

	return boxes
}
