package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"image/color"
	"image/png"
	"log"
	"math/rand/v2"
	"os"
)

type Level struct {
	width, height int
	data          [][]*TT
	tiles         [][]*Tile
}

func NewLevel(width, height int) *Level {
	l := &Level{
		width:  width,
		height: height,
		data:   make([][]*TT, width*height),
		tiles:  make([][]*Tile, width*height),
	}

	for x := 0; x < width; x++ {
		l.data[x] = make([]*TT, height)
		l.tiles[x] = make([]*Tile, height)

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

			tt, exists := TTs()[c]
			if !exists {
				log.Fatal("TT not found by color=", c)
			}

			level.data[x][y] = &tt

		}
	}

	level.generateBoxes()
	return level
}

func (l *Level) CollisionVectorToTile(position *vector2.Vector2, vector *vector2.Vector2) *Tile {
	vectorLength := vector.Magnitude()
	vectorNorm := vector.Normalize()
	vectorStep := vectorNorm.MulScalar(BoxSize * 0.5)
	v := &vector2.Vector2{}
	for v.Magnitude() < vectorLength {
		v = v.Add(vectorStep)
		ok, gridX, gridY := l.PosFromCoords(position.X+v.X, position.Y+v.Y)
		if !ok {
			continue
		}
		box := l.GetBoxSafe(gridX, gridY)
		if box != nil {
			return box
		}

	}

	return nil
}

func (l *Level) PosFromCoords(x, y float64) (inLevel bool, gridX, gridY int) {
	gridX = int(x / BoxSize)
	gridY = int(y / BoxSize)
	if gridX < 0 || gridY < 0 || gridX >= l.width || gridY >= l.height {
		return false, -1, -1
	}
	return true, gridX, gridY
}

//func (l *Level) boxFromCoords(x, y float64) *Box {
//	gridX := int(x / BoxSize)
//	gridY := int(y / BoxSize)
//	pos := l.Pos(gridX, gridY)
//	if pos == -1 {
//		return nil
//	}
//	return l.tiles[pos]
//}

func (l *Level) Noise() []float64 {
	level := make([]float64, l.width*l.height)
	for i := range level {
		level[i] = rand.Float64()
	}

	return level
}

func (l *Level) generateBoxes() {
	Assert(len(l.data) > 0)
	for x := 0; x < l.width; x++ {
		for y := 0; y < l.height; y++ {
			if l.data[x][y] != nil {
				tt := l.data[x][y]
				if tt.HasFlag(TTF_Air) {
					continue
				}
				newBox := NewTile(
					vector2.Vector2{
						(float64(x) + 0.5) * BoxSize,
						(float64(y) + 0.5) * BoxSize,
					},
					vector2.Vector2{
						X: BoxSize,
						Y: BoxSize,
					},
					tt.color,
					*tt,
				)
				l.tiles[x][y] = newBox
			}
		}
	}

}

func (l *Level) GetBoxSafe(gridX, gridY int) *Tile {
	if gridX < 0 || gridX >= l.width || gridY < 0 || gridY >= l.height {
		return nil
	}
	return l.tiles[gridX][gridY]
}
