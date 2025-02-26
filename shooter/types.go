package shooter

import (
	"image/color"
)

type Box struct {
	X, Y             float64
	color            color.RGBA
	topColl, botColl bool
}

type Game struct {
	player        *Player
	level         *Level
	bulletsHolder *EntityHolder[Bullet]
}
