package main

import (
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	screenWidth  = 640
	screenHeight = 480
	playerSize   = 20
	bulletSize   = 5
	playerSpeed  = 4
	bulletSpeed  = 8
)

type Game struct {
	player  Player
	bullets []Bullet
}

type Player struct {
	x, y     float64
	angle    float64
	cooldown int
}

type Bullet struct {
	x, y   float64
	angle  float64
	active bool
}

func (g *Game) Update() error {
	// Player movement
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		g.player.y -= playerSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		g.player.y += playerSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.player.x -= playerSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		g.player.x += playerSpeed
	}

	// Rotate player towards mouse
	mouseX, mouseY := ebiten.CursorPosition()
	g.player.angle = math.Atan2(float64(mouseY)-g.player.y, float64(mouseX)-g.player.x)

	// Shooting
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && g.player.cooldown <= 0 {
		bullet := Bullet{
			x:      g.player.x,
			y:      g.player.y,
			angle:  g.player.angle,
			active: true,
		}
		g.bullets = append(g.bullets, bullet)
		g.player.cooldown = 10
	}
	g.player.cooldown--

	// Update bullets
	for i := range g.bullets {
		if !g.bullets[i].active {
			continue
		}
		g.bullets[i].x += math.Cos(g.bullets[i].angle) * bulletSpeed
		g.bullets[i].y += math.Sin(g.bullets[i].angle) * bulletSpeed

		// Deactivate bullets that are off screen
		if g.bullets[i].x < 0 || g.bullets[i].x > screenWidth ||
			g.bullets[i].y < 0 || g.bullets[i].y > screenHeight {
			g.bullets[i].active = false
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// Draw player
	ebitenutil.DrawRect(screen, g.player.x-playerSize/2, g.player.y-playerSize/2, playerSize, playerSize, color.RGBA{0, 255, 0, 255})

	// Draw bullets
	for _, bullet := range g.bullets {
		if !bullet.active {
			continue
		}
		ebitenutil.DrawRect(screen, bullet.x-bulletSize/2, bullet.y-bulletSize/2, bulletSize, bulletSize, color.RGBA{255, 255, 0, 255})
	}

	// Draw debug info
	ebitenutil.DebugPrint(screen, "WASD to move, Left click to shoot")
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("2D Top-down Shooter")

	game := &Game{
		player: Player{
			x: screenWidth / 2,
			y: screenHeight / 2,
		},
		bullets: make([]Bullet, 0),
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
