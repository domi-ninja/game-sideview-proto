package main

import (
	"game/shooter"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	ebiten.SetWindowSize(shooter.ScreenWidth, shooter.ScreenHeight)
	ebiten.SetWindowTitle("Side-view Shooter")

	if err := ebiten.RunGame(shooter.NewGame()); err != nil {
		panic(err)
	}
}
