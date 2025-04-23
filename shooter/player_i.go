package shooter

import "github.com/hajimehoshi/ebiten/v2"

type PlayerI interface {
	Actor() *Actor
	Draw(g *Game, screen *ebiten.Image)
	Update(g *Game)
	DebugStateStr() string
	Gun() *GunType
	Pather() *Pather
}
