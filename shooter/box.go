package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"math"
)

type Line struct {
	start vector2.Vector2
	end   vector2.Vector2
	col   color.RGBA
}

type Box struct {
	pos                  *vector2.Vector2
	size                 *vector2.Vector2
	color                *color.RGBA
	debugColl            bool
	debugBoxesCollisions []*Box
	debugLines           []Line
	health               int
	tt                   TT
	halfSize             *vector2.Vector2
}

func NewBox(pos, size vector2.Vector2, color color.RGBA, tt TT) *Box {
	return &Box{
		pos:                  &pos,
		size:                 &size,
		color:                &color,
		debugBoxesCollisions: make([]*Box, 0),
		debugLines:           make([]Line, 0),
		health:               tt.health,
		tt:                   tt,

		halfSize: size.MulScalar(0.5),
	}
}

func (box *Box) Start() vector2.Vector2 {
	return vector2.Vector2{
		X: box.pos.X - box.halfSize.X,
		Y: box.pos.Y - box.halfSize.Y,
	}
}

func (box *Box) End() vector2.Vector2 {
	return vector2.Vector2{
		X: box.pos.X + box.halfSize.X,
		Y: box.pos.Y + box.halfSize.Y,
	}
}

func (box *Box) IsAround(v vector2.Vector2) bool {
	return v.X >= box.Start().X && v.X <= box.End().X &&
		v.Y >= box.Start().Y && v.Y <= box.End().Y
}

func (box *Box) Overlaps(b2 *Box) bool {
	A := []float64{box.Start().X, box.Start().Y, box.End().X, box.End().Y}
	B := []float64{b2.Start().X, b2.Start().Y, b2.End().X, b2.End().Y}
	// True if intersecting
	return !(A[0] > B[2] || A[2] < B[0] || A[1] > B[3] || A[3] < B[1])
}

func (box *Box) Clone() *Box {
	clone := NewBox(*box.pos, *box.size, *box.color, box.tt)
	clone.health = box.health
	return clone
}

func (box *Box) Corners() []vector2.Vector2 {
	return []vector2.Vector2{
		{
			X: box.Start().X,
			Y: box.Start().Y,
		},
		{
			X: box.End().X,
			Y: box.Start().Y,
		},
		{
			X: box.End().X,
			Y: box.End().Y,
		},
		{
			X: box.Start().X,
			Y: box.End().Y,
		},
	}
}

const largeNum = 1000000

func (box *Box) BoxCollisionShortestDistance(boxes []*Box) vector2.Vector2 {
	Assert(len(boxes) > 0)
	minDist := &vector2.Vector2{
		X: largeNum,
		Y: largeNum,
	}
	for _, b2 := range boxes {
		distance := box.Distance(b2)
		if math.Abs(distance.X) < math.Abs(minDist.X) {
			minDist.X = distance.X
		}
		if math.Abs(distance.Y) < math.Abs(minDist.Y) {
			minDist.Y = distance.Y
		}
	}

	Assert(minDist.X != largeNum)
	Assert(minDist.Y != largeNum)
	return *minDist
}

func (box *Box) Distance(b2 *Box) vector2.Vector2 {
	shortest := vector2.Vector2{
		X: largeNum,
		Y: largeNum,
	}
	for _, c1 := range box.Corners() {
		for _, c2 := range b2.Corners() {
			d := c1.Sub(&c2)
			if d.Magnitude() < shortest.Magnitude() {
				shortest = *d
			}
		}
	}

	Assert(shortest.X != largeNum)
	Assert(shortest.Y != largeNum)
	return shortest
}

func (box *Box) WithTT(tt TT) *Box {
	box2 := box.Clone()
	box2.tt = tt
	box2.health = tt.health
	box2.color = &tt.color
	return box2
}

func (box *Box) Draw(g *Game, screen *ebiten.Image) {

	//if box.debugColl {
	//	g.FilledRect(screen, box.Start().X, box.Start().Y, box.size.X, box.size.Y,
	//		&color.RGBA{R: 0xff, A: 0xff}, false)
	//} else {
	if box.health > 0 {

		hpPercent := float64(box.health)/float64(box.tt.health)*0.5 + 0.5
		g.FilledRect(screen, box.Start().X, box.Start().Y, box.size.X*hpPercent, box.size.Y*hpPercent, box.color,
			false)
	}
	//}

	for _, d := range box.debugBoxesCollisions {
		vector.StrokeRect(screen, float32(d.Start().X), float32(d.Start().Y), float32(d.size.X), float32(d.size.Y),
			1, d.color, true)
	}

	for _, d := range box.debugLines {
		vector.StrokeLine(screen, float32(d.start.X), float32(d.start.Y), float32(d.end.X), float32(d.end.Y),
			1, d.col, true)
	}
}

//func (b *Box) OverlapDistance() vector2.Vector2 {
//
//}
