package shooter

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"image"
	"log"
	"math"
)

type PlayerAnimation int

const (
	PlayerAnimation_idle      PlayerAnimation = iota
	PlayerAnimation_crouching PlayerAnimation = iota
	PlayerAnimation_jumping   PlayerAnimation = iota
	PlayerAnimation_run       PlayerAnimation = iota
	PlayerAnimation_wounded   PlayerAnimation = iota
	PlayerAnimation_dead      PlayerAnimation = iota

	FrameSize = 48
)

type PlayerGfxDef struct {
	animations map[PlayerAnimation]*AnimationDef
	img        *ebiten.Image
}

func (g *PlayerGfx) Image(playerAnimId PlayerAnimation, animationSpeed float64) *ebiten.Image {
	animation := g.PlayerGfxDef.animations[playerAnimId]
	g.currentFrame += animationSpeed * animation.fpsFactor
	if g.currentFrame >= float64(animation.len) {
		g.currentFrame = 0
	}
	log.Print(playerAnimId, (math.Floor(g.currentFrame)))
	return animation.images[int(math.Floor(g.currentFrame))]
}

type PlayerGfx struct {
	*PlayerGfxDef
	currentFrame float64
}

func NewPlayerGfx(atlasName string) *PlayerGfx {
	gfx := &PlayerGfx{
		// TODO not like this
		PlayerGfxDef: NewPlayerGfxDef(atlasName),
	}
	return gfx
}

func NewPlayerGfxDef(atlasName string) *PlayerGfxDef {
	atlasFileName := "levels/" + atlasName + ".png"
	img, _, err := ebitenutil.NewImageFromFile(atlasFileName)
	if err != nil {
		log.Fatal(err)
	}

	gfx := &PlayerGfxDef{
		img: img,
		animations: map[PlayerAnimation]*AnimationDef{
			PlayerAnimation_idle:      NewAnimationDef(1, 15),
			PlayerAnimation_crouching: NewAnimationDef(1, 15),
			PlayerAnimation_jumping:   NewAnimationDef(2, 15),
			PlayerAnimation_run:       NewAnimationDef(2, 15),
			PlayerAnimation_wounded:   NewAnimationDef(1, 15),
			PlayerAnimation_dead:      NewAnimationDef(1, 0),
		},
	}

	gfx.loadAnimationFrames(img)

	return gfx
}

func (g PlayerGfxDef) loadAnimationFrames(img *ebiten.Image) {
	sheetIdx := 0
	for animationId, animation := range g.animations {
		animation.images = make([]*ebiten.Image, animation.len)
		for af := 0; af < animation.len; af++ {
			log.Print("animationId", animationId, sheetIdx*FrameSize)
			animation.images[af] = img.SubImage(image.Rect(sheetIdx*FrameSize, 0, sheetIdx*FrameSize+FrameSize, FrameSize)).(*ebiten.Image)
			sheetIdx++
		}
	}
}
