package shooter

import (
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"log"
	"math"
)

const (
	ScreenWidth     = 1920
	ScreenHeight    = 1080
	playerSize      = 30
	fireDelayFrames = 5
	playerSpeed     = 4.0
	gravity         = 0.5
	jumpForce       = -15.0

	LevelWidth  = 100
	LevelHeight = 100
)

func NewGame() *Game {

	// Create level layout with boxes
	//level := NewLevel(LevelWidth, LevelHeight)
	level := LevelFromImage("levels/1.png")
	level.GenerateBoxes()

	log.Println(level.boxes)
	return &Game{
		player: Player{
			x: ScreenWidth / 4,
			y: ScreenHeight / 2,
		},
		bullets: make([]Bullet, 0),
		level:   level,
	}
}

func (g *Game) Update() error {
	// Add restart functionality
	if ebiten.IsKeyPressed(ebiten.KeyR) {
		*g = *NewGame()
		return nil
	}

	// Update mouse position
	mouseX, mouseY := ebiten.CursorPosition()

	// Calculate player angle based on mouse position
	dx := float64(mouseX) - g.player.x
	dy := float64(mouseY) - g.player.y
	g.player.angle = math.Atan2(dy, dx)

	// Apply gravity and vertical movement
	g.player.velY += gravity
	newY := g.player.y + g.player.velY

	// Box collision detection
	g.player.grounded = false
	playerLeft := g.player.x - playerSize/2
	playerRight := g.player.x + playerSize/2
	playerTop := newY - playerSize/2
	playerBottom := newY + playerSize/2

	for _, box := range g.level.boxes {
		// Check if player overlaps with box
		if playerRight > box.X && playerLeft < box.X+BoxSize &&
			playerBottom > box.Y && playerTop < box.Y+BoxSize {

			// Vertical collision
			if g.player.velY > 0 && g.player.y+playerSize/2 <= box.Y {
				// Landing on top of box
				newY = box.Y - playerSize/2
				g.player.velY = 0
				g.player.grounded = true
			} else if g.player.velY < 0 && g.player.y-playerSize/2 >= box.Y+BoxSize {
				// Hitting bottom of box
				newY = box.Y + BoxSize + playerSize/2
				g.player.velY = 0
			}

			// Horizontal collision
			if g.player.x < box.X {
				g.player.x = box.X - playerSize/2
			} else if g.player.x > box.X+BoxSize {
				g.player.x = box.X + BoxSize + playerSize/2
			}
		}
	}

	g.player.y = newY

	// Jump when space is pressed and player is grounded
	if ebiten.IsKeyPressed(ebiten.KeySpace) && g.player.grounded {
		g.player.velY = jumpForce
		g.player.grounded = false
	}

	// Horizontal movement
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.player.x -= playerSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		g.player.x += playerSpeed
	}

	// Keep player in bounds
	g.player.x = math.Max(playerSize/2, math.Min(ScreenWidth-playerSize/2, g.player.x))

	// Update shooting with delay
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && g.player.shotCool <= 0 {
		g.bullets = append(g.bullets, Bullet{
			x:     g.player.x,
			y:     g.player.y,
			angle: g.player.angle,
			speed: 50,
		})
		g.player.shotCool = fireDelayFrames
	}
	if g.player.shotCool > 0 {
		g.player.shotCool--
	}

	// Update bullets
	for i := len(g.bullets) - 1; i >= 0; i-- {
		g.bullets[i].x += math.Cos(g.bullets[i].angle) * g.bullets[i].speed
		g.bullets[i].y += math.Sin(g.bullets[i].angle) * g.bullets[i].speed

		// Remove bullets that are off screen
		if g.bullets[i].x < 0 || g.bullets[i].x > ScreenWidth ||
			g.bullets[i].y < 0 || g.bullets[i].y > ScreenHeight {
			g.bullets = append(g.bullets[:i], g.bullets[i+1:]...)
		}
	}

	return nil
}

var colorBullet = randomColor()
var colorPlayer = randomColor()
var colorLine = randomColor()
var bgColor = randomColor()

func (g *Game) Draw(screen *ebiten.Image) {

	screen.Fill(bgColor)
	// Draw boxes
	for _, box := range g.level.boxes {
		fmt.Println(box.X)
		ebitenutil.DrawRect(screen, box.X, box.Y, BoxSize, BoxSize, randomColor())
	}

	// Draw player
	ebitenutil.DrawRect(screen, g.player.x-playerSize/2, g.player.y-playerSize/2, playerSize, playerSize, colorPlayer)

	// Draw bullets
	for _, bullet := range g.bullets {
		ebitenutil.DrawCircle(screen, bullet.x, bullet.y, 3, colorBullet)
	}

	// Draw aim line
	ebitenutil.DrawLine(screen, g.player.x, g.player.y,
		g.player.x+math.Cos(g.player.angle)*300,
		g.player.y+math.Sin(g.player.angle)*300, colorLine)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
