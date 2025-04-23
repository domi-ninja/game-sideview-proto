package main

import (
	"game/shooter"
	"github.com/hajimehoshi/ebiten/v2"
	"log"
	"net/http"
	_ "net/http/pprof"
)

func main() {
	ebiten.SetWindowSize(shooter.ScreenWidth, shooter.ScreenHeight)
	ebiten.SetWindowTitle("Side-view Shooter")

	go func() {
		log.Println(http.ListenAndServe("localhost:6060", nil))

	}()
	if err := ebiten.RunGame(shooter.NewGame()); err != nil {
		panic(err)
	}
}
