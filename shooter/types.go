package shooter

import "image/color"

type Box struct {
	X, Y  float64
	color color.RGBA
}

type Game struct {
	player  Player
	bullets []Bullet
	level   *Level
}

type Player struct {
	x, y     float64
	angle    float64
	shotCool float64
	velY     float64
	grounded bool
}

type Bullet struct {
	x, y  float64
	angle float64
	speed float64
}
