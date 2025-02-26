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

type Box struct {
	X, Y             float64
	color            color.RGBA
	topColl, botColl bool
}

type Game struct {
	player        *Player
	level         *Level
	bulletsHolder *EntityHolder[Bullet]
}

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
		level:         level,
		bulletsHolder: NewEntityHolder[Bullet](),
	}
}

func (g *Game) Update() error {

	g.bulletsHolder.Clean()

	// Add restart functionality
	if ebiten.IsKeyPressed(ebiten.KeyR) {
		*g = *NewGame()
		return nil
	}

	// Update mouse position
	mouseX, mouseY := ebiten.CursorPosition()

	g.UpdatePlayer(mouseX, mouseY)
	g.UpdateBullets()

	return nil
}

type Tile struct {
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

	g.DrawBullets(screen)

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
