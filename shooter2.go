package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	screenWidth     = 800
	screenHeight    = 600
	playerSize      = 30
	fireDelayFrames = 5
	playerSpeed     = 4.0
	gravity         = 0.5
	jumpForce       = -15.0
	boxSize         = 40
)

type Box struct {
	x, y float64
}

type Game struct {
	player  Player
	bullets []Bullet
	boxes   []Box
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

func NewGame() *Game {
	// Create level layout with boxes
	boxes := []Box{
		// Ground platform
		{x: 0, y: screenHeight - boxSize},
		{x: boxSize, y: screenHeight - boxSize},
		{x: boxSize * 2, y: screenHeight - boxSize},
		{x: boxSize * 3, y: screenHeight - boxSize},
		{x: boxSize * 4, y: screenHeight - boxSize},

		// Floating platforms
		{x: boxSize * 6, y: screenHeight - boxSize*3},
		{x: boxSize * 7, y: screenHeight - boxSize*3},
		{x: boxSize * 8, y: screenHeight - boxSize*3},

		{x: boxSize * 12, y: screenHeight - boxSize*5},
		{x: boxSize * 13, y: screenHeight - boxSize*5},

		// Vertical obstacle
		{x: boxSize * 10, y: screenHeight - boxSize},
		{x: boxSize * 10, y: screenHeight - boxSize*2},
		{x: boxSize * 10, y: screenHeight - boxSize*3},
	}

	return &Game{
		player: Player{
			x: screenWidth / 4,
			y: screenHeight / 2,
		},
		bullets: make([]Bullet, 0),
		boxes:   boxes,
	}
}

func (g *Game) Update() error {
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

	for _, box := range g.boxes {
		// Check if player overlaps with box
		if playerRight > box.x && playerLeft < box.x+boxSize &&
			playerBottom > box.y && playerTop < box.y+boxSize {

			// Vertical collision
			if g.player.velY > 0 && g.player.y+playerSize/2 <= box.y {
				// Landing on top of box
				newY = box.y - playerSize/2
				g.player.velY = 0
				g.player.grounded = true
			} else if g.player.velY < 0 && g.player.y-playerSize/2 >= box.y+boxSize {
				// Hitting bottom of box
				newY = box.y + boxSize + playerSize/2
				g.player.velY = 0
			}

			// Horizontal collision
			if g.player.x < box.x {
				g.player.x = box.x - playerSize/2
			} else if g.player.x > box.x+boxSize {
				g.player.x = box.x + boxSize + playerSize/2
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
	g.player.x = math.Max(playerSize/2, math.Min(screenWidth-playerSize/2, g.player.x))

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
		if g.bullets[i].x < 0 || g.bullets[i].x > screenWidth ||
			g.bullets[i].y < 0 || g.bullets[i].y > screenHeight {
			g.bullets = append(g.bullets[:i], g.bullets[i+1:]...)
		}
	}

	return nil
}

var colorBullet = color.RGBA{0xFF, 0xFF, 0xAA, 0xFF}
var colorPlayer = color.RGBA{0xFF, 0xFF, 0xAA, 0xFF}
var colorLine = color.RGBA{0xFF, 0xFF, 0xAA, 0xFF}

func (g *Game) Draw(screen *ebiten.Image) {
	// Draw boxes
	for _, box := range g.boxes {
		ebitenutil.DrawRect(screen, box.x, box.y, boxSize, boxSize, color.RGBA{0x80, 0x80, 0x80, 0xFF})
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
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Side-view Shooter")

	if err := ebiten.RunGame(NewGame()); err != nil {
		panic(err)
	}
}
