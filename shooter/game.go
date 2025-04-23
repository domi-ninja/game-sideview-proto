package shooter

import (
	"fmt"
	"image/color"
	"log"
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
	// Box collision detection
	g.player.grounded = false

	var newX float64
	var newY float64

	steps := int(math.Ceil(math.Max(g.player.velY/float64(BoxSize), g.player.velX/float64(BoxSize))))
	log.Print(steps)
	for step := 0; step < steps; step++ {
		f := (float64(step) + 1) / float64(steps)
		log.Print(f)

		newY = g.player.y + g.player.velY*f
		newX = g.player.x + g.player.velX*f

		g.player.newY = newY
		g.player.newX = newX

		coll := false

		for _, box := range g.level.boxes {
			box.topColl = false
			box.botColl = false

			playerLeft := newX - playerSizeX/2
			playerRight := newX + playerSizeX/2
			playerTop := newY - playerSizeY/2
			playerBottom := newY + playerSizeY/2

			// Check if player overlaps with box
			if playerBottom > box.Y && playerTop < box.Y+BoxSize && playerRight > box.X && playerLeft < box.X+BoxSize {
				coll = true
				if g.player.velY > 0 && playerBottom >= box.Y {
					// Landing on top of box
					newY = box.Y - playerSizeY/2
					g.player.velY = 0
					g.player.grounded = true
					box.topColl = true
				} else if g.player.velY < 0 && g.player.y-playerSizeY/2 >= box.Y+BoxSize {
					// // Hitting bottom of box
					newY = box.Y + BoxSize + playerSizeY/2
					g.player.velY = 0
					box.botColl = true
				}

				// if playerRight > box.X {
				// 	newX = box.X - playerSizeX/2 - 10
				// 	g.player.velX = 0
				// }
				// if playerLeft < box.X+BoxSize {
				// 	newX = box.X + BoxSize + playerSizeX/2 + 10
				// 	g.player.velX = 0
				// }

			}
		}

		if coll {
			break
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

var colorBullet = randomColor(0xff)
var colorPlayer = randomColor(0xff)
var colorLine = randomColor(0xff)
var bgColor = randomColor(0x44)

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
	ebitenutil.DrawRect(screen, g.player.newX-playerSizeX/2, g.player.newY-playerSizeY/2, playerSizeX, playerSizeY, color.RGBA{0xff, 0xaa, 0x00, 0xff})
	ebitenutil.DrawRect(screen, g.player.x-playerSizeX/2, g.player.y-playerSizeY/2, playerSizeX, playerSizeY, colorPlayer)
	ebitenutil.DrawLine(screen, g.player.x, g.player.y, g.player.x+g.player.velX*5, g.player.y+g.player.velY*5, color.RGBA{0xff, 0xff, 0xff, 0xff})

	// Draw aim line
	ebitenutil.DrawLine(screen, g.player.x, g.player.y,
		g.player.x+math.Cos(g.player.angle)*3000,
		g.player.y+math.Sin(g.player.angle)*3000, colorLine)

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
