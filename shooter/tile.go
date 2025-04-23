package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"image/color"
)

type Tile struct {
	*Box

	color                *color.RGBA
	debugColl            bool
	debugBoxesCollisions []*Box
	debugLines           []Line
	health               int
	tt                   TT
	touched              bool
}

func NewTile(pos, size vector2.Vector2, color color.RGBA, tt TT) *Tile {
	return &Tile{
		Box:                  NewBox(pos, size),
		color:                &color,
		debugBoxesCollisions: make([]*Box, 0),
		debugLines:           make([]Line, 0),
		health:               tt.health,
		tt:                   tt,
	}
}

func (box *Tile) Clone() *Tile {
	clone := NewTile(*box.pos, *box.size, *box.color, box.tt)
	clone.health = box.health
	return clone
}

func (box *Tile) WithTT(tt TT) *Tile {
	box2 := box.Clone()
	box2.tt = tt
	box2.health = tt.health
	box2.color = &tt.color
	return box2
}

func (box *Tile) Draw(g *Game, screen *ebiten.Image) {

	//if box.debugColl {
	//	g.FilledRect(screen, box.Start().X, box.Start().Y, box.bulletSize.X, box.bulletSize.Y,
	//		&color.RGBA{R: 0xff, A: 0xff}, false)
	//} else {
	if box.health > 0 {

		hpPercent := float64(box.health)/float64(box.tt.health)*0.5 + 0.5
		g.DrawFilledRect(screen, box.Start().X, box.Start().Y, box.size.X*hpPercent, box.size.Y*hpPercent, box.color,
			false)
	}

}
