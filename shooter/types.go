package shooter

import "image/color"

type Box struct {
	X, Y             float64
	color            color.RGBA
	topColl, botColl bool
}

type Game struct {
	player  *Player
	bullets []*Bullet
	level   *Level
}

type Player struct {
	x, y       float64
	angle      float64
	shotCool   float64
	velY, velX float64
	grounded   bool

	newX, newY float64
}

type Bullet struct {
	destroyed    bool
	life         int
	x, y         float64
	prevX, prevY float64
	angle        float64
	speed        float64

	ric float64
}
