package shooter

import (
	"image/color"
	"image/png"
	"log"
	"math/rand/v2"
	"os"
)

type Level struct {
	width, height int
	data          []Data
	boxes         []Box
}

const BoxSize = 30

func NewLevel(width, height int) *Level {
	l := &Level{
		width:  width,
		height: height,
		data:   make([]Data, width*height),
	}

	return l
}

// fuck you
func ColorShit(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()

	return color.RGBA{
		R: uint8(r),
		G: uint8(g),
		B: uint8(b),
		A: uint8(a),
	}
}

func LevelFromImage(filename string) *Level {
	bytes, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	png, err2 := png.Decode(bytes)
	if err2 != nil {
		log.Fatal(err)
	}

	width := png.Bounds().Size().X
	height := png.Bounds().Size().Y
	level := NewLevel(width, height)
	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			c := ColorShit(png.At(x, y))
			if c.R != 255 {
				pos := level.Pos(x, y)
				if pos == -1 {
					continue
				}
				level.data[pos].flags = 1
				level.data[pos].color = c
			}
		}
	}
	return level
}

func (l *Level) Pos(x, y int) int {
	if x < 0 || y < 0 || x >= l.width || y >= l.height {
		return -1
	}
	return y + x*l.height
}

type Data struct {
	flags int
	color color.RGBA
}

func (l *Level) Noise() []float64 {
	level := make([]float64, l.width*l.height)
	for i := range level {
		level[i] = rand.Float64()
	}

	return level
}

func (l *Level) GenerateBoxes() {
	boxes := make([]Box, 0)

	Assert(len(l.data) > 0)
	Assert(l.Pos(l.width, l.height) < len(l.data))
	for x := 0; x < l.width; x++ {
		for y := 0; y < l.height; y++ {
			if l.data[l.Pos(x, y)].flags != 0 {
				boxes = append(boxes, Box{
					float64(x) * BoxSize,
					float64(y) * BoxSize,
					l.data[l.Pos(x, y)].color,
					false,
					false,
				})
			}
		}
	}
	l.boxes = boxes
}
