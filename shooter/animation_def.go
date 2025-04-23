package shooter

import "github.com/hajimehoshi/ebiten/v2"

type AnimationDef struct {
	start, end int
	images     []*ebiten.Image
}

func (a AnimationDef) FramesCount() int {
	return a.end - a.start + 1
}

func NewAnimationDef(start int, end int) *AnimationDef {
	return &AnimationDef{
		start: start,
		end:   end,
	}
}
