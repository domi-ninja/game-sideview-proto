package shooter

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	ScreenWidth     = 1920
	ScreenHeight    = 1080
	playerSizeX     = 20
	playerSizeY     = 40
	fireDelayFrames = 2
	playerSpeed     = .5
	gravity         = 1
	jumpForce       = -10.0

	LevelWidth  = 100
	LevelHeight = 100
)

func NewGame() *Game {

	// Create level layout with boxes
	//level := NewLevel(LevelWidth, LevelHeight)
	level := LevelFromImage("levels/1.png")
	level.GenerateBoxes()

	return &Game{
		player: &Player{
			x: ScreenWidth / 4,
			y: 0,
		},
		bullets: make([]*Bullet, 0),
		level:   level,
	}
}

func NewBullet(x, y, angle float64) *Bullet {
	return &Bullet{
		life:      100,
		destroyed: false,
		x:         x,
		y:         y,
		angle:     angle,
		speed:     500,
		ric:       0.5,
	}
}

func (g *Game) Update() error {

	// if slices.ContainsFunc(g.bullets, func(b) bool { return b.destroyed }) {
	bullets := make([]*Bullet, 0)
	for _, b := range g.bullets {
		if !b.destroyed {
			bullets = append(bullets, b)
		}
	}
	g.bullets = bullets
	// }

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
	newX := g.player.x + g.player.velX

	// Box collision detection
	g.player.grounded = false

	for _, box := range g.level.boxes {
		box.topColl = false
		box.botColl = false

		playerLeft := newX - playerSizeX/2
		playerRight := newX + playerSizeX/2
		playerTop := newY - playerSizeY/2
		playerBottom := newY + playerSizeY/2

		// Check if player overlaps with box
		if playerBottom > box.Y && playerTop < box.Y+BoxSize && playerRight > box.X && playerLeft < box.X+BoxSize {
			if g.player.velY > 0 && playerBottom >= box.Y {
				// Landing on top of box
				newY = box.Y - playerSizeY/2
				g.player.velY = 0
				g.player.grounded = true
				box.topColl = true
				continue
			} else if g.player.velY < 0 && g.player.y-playerSizeY/2 >= box.Y+BoxSize {
				// // Hitting bottom of box
				newY = box.Y + BoxSize + playerSizeY/2
				g.player.velY = 0
				box.botColl = true
				continue
			}
		}
	}

	for _, box := range g.level.boxes {
		box.topColl = false
		box.botColl = false

		playerLeft := newX - playerSizeX/2
		playerRight := newX + playerSizeX/2
		playerTop := newY - playerSizeY/2
		playerBottom := newY + playerSizeY/2

		// Check if player overlaps with box
		if playerBottom > box.Y && playerTop < box.Y+BoxSize && playerRight > box.X && playerLeft < box.X+BoxSize {
			if playerRight > box.X {
				newX = box.X - playerSizeX/2 - 5
				g.player.velX = 0
			} else if playerLeft < box.X+BoxSize {
				newX = box.X + BoxSize + playerSizeX/2 + 5
				g.player.velX = 0
			}

		}
	}

	g.player.x = newX
	g.player.y = newY

	// Jump when space is pressed and player is grounded
	if ebiten.IsKeyPressed(ebiten.KeySpace) && g.player.grounded {
		g.player.velY = jumpForce
		g.player.grounded = false
	}

	// Horizontal movement
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.player.velX -= playerSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		g.player.velX += playerSpeed
	}
	g.player.velX *= 0.9

	// Update shooting with delay
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && g.player.shotCool <= 0 {
		g.bullets = append(g.bullets, NewBullet(g.player.x, g.player.y, g.player.angle))
		g.player.shotCool = fireDelayFrames
	}
	if g.player.shotCool > 0 {
		g.player.shotCool--
	}

	g.UpdateBullets()

	return nil
}

type Tile struct {
}

func (g *Game) UpdateBullets() {
	// Update bullets
	for i := len(g.bullets) - 1; i >= 0; i-- {
		bullet := g.bullets[i]

		bullet.prevX = bullet.x
		bullet.prevY = bullet.y

		dx := math.Cos(bullet.angle) * bullet.speed
		dy := math.Sin(bullet.angle) * bullet.speed

		steps := math.Ceil(bullet.speed / BoxSize)
		var step float64
		for step = 0; step < steps; step++ {
			f := step / steps
			x := bullet.x + dx*f
			y := bullet.y + dy*f

			collRes := g.CheckCollision(x, y)
			if collRes != nil {
				bullet.destroyed = true
				break
			}
		}

		if !bullet.destroyed {
			bullet.x += dx
			bullet.y += dy
		} else {
			bullet.x += dx * (step - 1) / steps
			bullet.y += dy * (step - 1) / steps
		}

		bullet.life--
		// Remove bullets that are off screen
		if bullet.life <= 0 {
			bullet.destroyed = true
		}
	}
}

type CollResult struct {
	box Box
}

func (g *Game) CheckCollision(x, y float64) *CollResult {
	for _, b := range g.level.boxes {
		if x > b.X && x < b.X+BoxSize && y > b.Y && y < b.X+BoxSize {
			return &CollResult{
				box: b,
			}
		}
	}

	return nil
}

var colorBullet = randomColor()
var colorPlayer = randomColor()
var colorLine = randomColor()
var bgColor = randomColor()

func (g *Game) Draw(screen *ebiten.Image) {

	ebitenutil.DebugPrint(screen, fmt.Sprintf("dwdw"))

	screen.Fill(bgColor)
	// Draw boxes
	for _, box := range g.level.boxes {
		if box.topColl {
			ebitenutil.DrawRect(screen, box.X, box.Y, BoxSize, BoxSize, color.RGBA{0xff, 0, 0, 0xff})
		} else if box.botColl {
			ebitenutil.DrawRect(screen, box.X, box.Y, BoxSize, BoxSize, color.RGBA{0xff, 0, 0xff, 0xff})
		} else {
			ebitenutil.DrawRect(screen, box.X, box.Y, BoxSize, BoxSize, box.color)
		}
	}

	// Draw player
	ebitenutil.DrawRect(screen, g.player.x-playerSizeX/2, g.player.y-playerSizeY/2, playerSizeX, playerSizeY, colorPlayer)

	// Draw aim line
	ebitenutil.DrawLine(screen, g.player.x, g.player.y,
		g.player.x+math.Cos(g.player.angle)*300,
		g.player.y+math.Sin(g.player.angle)*300, colorLine)

	// Draw bullets
	for _, bullet := range g.bullets {
		ebitenutil.DrawLine(screen, bullet.prevX, bullet.prevY, bullet.x, bullet.y, colorBullet)
		if !bullet.destroyed {
			ebitenutil.DrawCircle(screen, bullet.x, bullet.y, 3, colorBullet)
		} else {
			ebitenutil.DrawCircle(screen, bullet.x, bullet.y, 30, colorBullet)
		}
	}

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
