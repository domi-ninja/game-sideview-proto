package shooter

import (
	"image/color"
	"image/png"
	"log"
	"math/rand/v2"
	"os"

	"github.com/jakecoffman/cp/v2"
	"github.com/jakecoffman/cpebiten"
)

type Level struct {
	width, height int
	data          []*TT
	boxes         []Box
}

const BoxSize = 30

func NewLevel(width, height int) *Level {
	l := &Level{
		width:  width,
		height: height,
		data:   make([]*TT, width*height),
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

			pos := level.Pos(x, y)
			if pos == -1 {
				continue
			}

			tt, exists := TTs()[c]
			if !exists {
				continue
			}
			log.Print(tt)
			level.data[pos] = &tt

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

type TT struct {
	color color.RGBA
	flags int
}

func TTs() map[color.RGBA]TT {
	return map[color.RGBA]TT{
		color.RGBA{0, 0, 0, 0xff}: TT{
			color: color.RGBA{0x99, 0x99, 0x99, 0xff},
			flags: 0,
		},
		color.RGBA{0, 0, 0xff, 0xff}: TT{
			color: color.RGBA{0x99, 0x99, 0xff, 0xff},
			flags: TTF_Glass | 0,
		},
	}
}

func (tt TT) HasFlag(flag int) bool {
	return ((1 << flag) & tt.flags) != 0
}

const (
	TTF_Glass = iota
)

func (l *Level) Noise() []float64 {
	level := make([]float64, l.width*l.height)
	for i := range level {
		level[i] = rand.Float64()
	}

	return level
}

func (l *Level) GenerateBoxes(space *cp.Space) {
	boxes := make([]Box, 0)
	mass := 1.0

	Assert(len(l.data) > 0)
	Assert(l.Pos(l.width, l.height) < len(l.data))
	for x := 0; x < l.width; x++ {
		for y := 0; y < l.height; y++ {
			if l.data[l.Pos(x, y)] != nil {
				pos := cp.Vector{float64(x) * BoxSize, float64(y) * BoxSize}
				cpebiten.AddBox(space, pos, mass, BoxSize, BoxSize)
				// 	boxes = append(boxes, Box{
				// 		float64(x) * BoxSize,
				// 		float64(y) * BoxSize,
				// 		l.data[l.Pos(x, y)].color,
				// 		false,
				// 		false,
				// 	})
				// }
			}
		}
	}
	l.boxes = boxes
}
