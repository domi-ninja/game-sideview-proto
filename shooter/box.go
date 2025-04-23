package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"image/color"
)

type Box struct {
	pos       *vector2.Vector2
	size      *vector2.Vector2
	color     *color.RGBA
	debugColl bool
}

func NewBox(pos, size vector2.Vector2, color color.RGBA) *Box {
	return &Box{
		pos:   &pos,
		size:  &size,
		color: &color,
	}
}

func (b *Box) Start() vector2.Vector2 {
	return vector2.Vector2{
		X: b.pos.X - b.size.X/2,
		Y: b.pos.Y - b.size.Y/2,
	}
}

func (b *Box) End() vector2.Vector2 {
	return vector2.Vector2{
		X: b.pos.X + b.size.X/2,
		Y: b.pos.Y + b.size.Y/2,
	}
}

func (b *Box) IsAround(v vector2.Vector2) bool {
	return v.X >= b.Start().X && v.X <= b.End().X &&
		v.Y >= b.Start().Y && v.Y <= b.End().Y
}

func (b *Box) Overlaps(b2 *Box) bool {
	A := []float64{b.Start().X, b.Start().Y, b.End().X, b.End().Y}
	B := []float64{b2.Start().X, b2.Start().Y, b2.End().X, b2.End().Y}
	// True if intersecting
	return !(A[0] > B[2] || A[2] < B[0] || A[1] > B[3] || A[3] < B[1])
}

func (box *Box) Draw(screen *ebiten.Image) {
	if box.debugColl {
		ebitenutil.DrawRect(screen, box.Start().X, box.Start().Y, box.size.X, box.size.Y, color.RGBA{0xff, 0, 0, 0xff})
	} else {
		ebitenutil.DrawRect(screen, box.Start().X, box.Start().Y, box.size.X, box.size.Y, box.color)
	}
}

func (b *Box) Clone() *Box {
	return NewBox(*b.pos, *b.size, *b.color)
}
