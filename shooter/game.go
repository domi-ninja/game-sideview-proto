package shooter

import (
	"fmt"
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

const (
	ScreenWidth     = 1920
	ScreenHeight    = 1080
	playerSizeX     = 20
	playerSizeY     = 40
	fireDelayFrames = 2
	playerSpeedX    = .5
	gravity         = 1
	jumpForce       = -10.0

	LevelWidth  = 100
	LevelHeight = 100
)

type Game struct {
	player        *Player
	level         *Level
	bulletsHolder *EntityHolder[Bullet]
	mouse         vector2.Vector2
}

func HandlePlayerInput() {}

func NewGame() *Game {

	// Create level layout with boxes
	//level := NewLevel(LevelWidth, LevelHeight)
	level := LevelFromImage("levels/1.png")
	level.GenerateBoxes()

	player := NewPlayer()
	Assert(player.box.pos.X != 0)
	return &Game{
		player:        player,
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
	g.mouse = vector2.Vector2{float64(mouseX), float64(mouseY)}
	Assert(g.player.box.pos.X != 0)
	g.player.UpdatePlayer(g)
	g.UpdateBullets()

	return nil
}

type Tile struct {
}

var colorBullet = randomColor(0xff)
var colorPlayer = randomColor(0xff)
var colorLine = randomColor(0xff)
var bgColor = randomColor(0x44)

func (g *Game) Draw(screen *ebiten.Image) {

	screen.Fill(bgColor)
	ebitenutil.DebugPrint(screen, fmt.Sprintf(g.player.DebugStateStr()))

	// Draw boxes
	for _, box := range g.level.boxes {
		box.Draw(screen)
	}

	// Draw player
	g.player.Draw(g, screen)

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) GetBoxCollisions(b *Box) (coll bool, with interface{}) {
	for _, box := range g.level.boxes {
		box.debugColl = false
		if box.Overlaps(b) {
			box.debugColl = true
			return true, box
		}
	}
	return false, nil
}
