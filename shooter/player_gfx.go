package shooter

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"image"
	"log"
)

type PlayerAnimation int

const (
	PlayerAnimation_idle    PlayerAnimation = iota
	PlayerAnimation_run     PlayerAnimation = iota
	PlayerAnimation_wounded PlayerAnimation = iota
	PlayerAnimation_dead    PlayerAnimation = iota

	FrameSize = 32
)

type PlayerGfx struct {
	animations map[PlayerAnimation]*AnimationDef
	img        *ebiten.Image
}

func (g PlayerGfx) Image(playerAnimId PlayerAnimation) *ebiten.Image {
	return g.animations[playerAnimId].images[0]
}

func NewPlayerGfx(atlasName string) *PlayerGfx {
	atlasFileName := "levels/" + atlasName + ".png"
	img, _, err := ebitenutil.NewImageFromFile(atlasFileName)
	if err != nil {
		log.Fatal(err)
	}

	gfx := &PlayerGfx{
		img: img,
		animations: map[PlayerAnimation]*AnimationDef{
			PlayerAnimation_idle:    NewAnimationDef(1, 1),
			PlayerAnimation_run:     NewAnimationDef(2, 4),
			PlayerAnimation_wounded: NewAnimationDef(5, 5),
			PlayerAnimation_dead:    NewAnimationDef(6, 6),
		},
	}

	gfx.loadAnimationFrames(img)

	return gfx
}

func (g PlayerGfx) loadAnimationFrames(img *ebiten.Image) {
	sheetIdx := 0
	for _, animation := range g.animations {
		animation.images = make([]*ebiten.Image, animation.FramesCount())
		for af := 0; af < animation.FramesCount(); af++ {
			animation.images[af] = img.SubImage(image.Rect(sheetIdx*FrameSize, 0, FrameSize, FrameSize)).(*ebiten.Image)
			sheetIdx++
		}
	}
}
