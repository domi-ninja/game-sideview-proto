package main

import (
	"fmt"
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
	enemySize    = 20
	enemySpeed   = 2
	spawnRate    = 60 // Spawn enemy every 60 frames
)

type Game struct {
	player  Player
	bullets []Bullet
	enemies []Enemy
	score   int
	ticks   int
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

type Enemy struct {
	x, y   float64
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

	// Spawn enemies
	g.ticks++
	if g.ticks%spawnRate == 0 {
		// Spawn from random edge of screen
		var x, y float64
		side := g.ticks % 4
		switch side {
		case 0: // top
			x = float64(g.ticks % screenWidth)
			y = -enemySize
		case 1: // right
			x = screenWidth + enemySize
			y = float64(g.ticks % screenHeight)
		case 2: // bottom
			x = float64(g.ticks % screenWidth)
			y = screenHeight + enemySize
		case 3: // left
			x = -enemySize
			y = float64(g.ticks % screenHeight)
		}

		enemy := Enemy{
			x:      x,
			y:      y,
			active: true,
		}
		g.enemies = append(g.enemies, enemy)
	}

	// Update enemies
	for i := range g.enemies {
		if !g.enemies[i].active {
			continue
		}

		// Move towards player
		dx := g.player.x - g.enemies[i].x
		dy := g.player.y - g.enemies[i].y
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist != 0 {
			g.enemies[i].x += (dx / dist) * enemySpeed
			g.enemies[i].y += (dy / dist) * enemySpeed
		}

		// Check collision with bullets
		for j := range g.bullets {
			if !g.bullets[j].active {
				continue
			}

			bulletDx := g.bullets[j].x - g.enemies[i].x
			bulletDy := g.bullets[j].y - g.enemies[i].y
			if math.Sqrt(bulletDx*bulletDx+bulletDy*bulletDy) < (enemySize+bulletSize)/2 {
				g.enemies[i].active = false
				g.bullets[j].active = false
				g.score += 100
				break
			}
		}

		// Check collision with player
		playerDx := g.player.x - g.enemies[i].x
		playerDy := g.player.y - g.enemies[i].y
		if math.Sqrt(playerDx*playerDx+playerDy*playerDy) < (enemySize+playerSize)/2 {
			// Game over logic could go here
			g.enemies[i].active = false
		}
	}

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

	// Draw enemies
	for _, enemy := range g.enemies {
		if !enemy.active {
			continue
		}
		ebitenutil.DrawRect(screen, enemy.x-enemySize/2, enemy.y-enemySize/2, enemySize, enemySize, color.RGBA{255, 0, 0, 255})
	}

	// Update debug info to show score
	ebitenutil.DebugPrint(screen, fmt.Sprintf("WASD to move, Left click to shoot\nScore: %d", g.score))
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
		enemies: make([]Enemy, 0),
	}

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
