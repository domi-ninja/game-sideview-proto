package shooter

import "github.com/hajimehoshi/ebiten/v2"

type AnimationDef struct {
	images    []*ebiten.Image
	fpsFactor float64
	len       int
}

func NewAnimationDef(len int, fps int) *AnimationDef {
	return &AnimationDef{
		len:       len,
		fpsFactor: float64(fps) / 60.,
	}
}
