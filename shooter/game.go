package shooter

import (
	"fmt"
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"math"
)

const (
	ScreenWidth  = 1920
	ScreenHeight = 1080
	playerSizeX  = 20
	playerSizeY  = 30
	playerSpeedX = .5
	gravity      = 1
	jumpForce    = -10.0

	bounceFactorX   = 0.5
	playerFrictionX = 0.95
	BoxSize         = 10

	LevelWidth  = 100
	LevelHeight = 100
)

type Game struct {
	player        *Player
	level         *Level
	bulletsHolder *EntityHolder[Bullet]
	mouse         vector2.Vector2
	skipCounter   int
	stopped       bool
	debugSlowdown int
	enemiesHolder *EntityHolder[Player]

	cameraPos *vector2.Vector2
}

func HandlePlayerInput() {}

func NewGame() *Game {

	// Create level layout with boxes
	//level := NewLevel(LevelWidth, LevelHeight)
	level := LevelFromImage("levels/1.png")
	level.GenerateBoxes()
	player := NewPlayer()
	Assert(player.box.pos.X != 0)
	game := &Game{
		player:        player,
		level:         level,
		bulletsHolder: NewEntityHolder[Bullet](),
		enemiesHolder: NewEntityHolder[Player](),

		cameraPos: &vector2.Vector2{0, 0},
	}
	//game.SpawnEnemies()
	game.enemiesHolder.AddEntity(player)
	return game
}

func (g *Game) Update() error {

	if g.DebugInputs() {
		return nil
	}

	g.bulletsHolder.Clean()

	// Update mouse position
	mouseX, mouseY := ebiten.CursorPosition()
	g.mouse = vector2.Vector2{float64(mouseX), float64(mouseY)}
	Assert(g.player.box.pos.X != 0)
	g.player.UpdatePlayer(g)
	g.UpdateBullets()
	g.UpdateBoxes()
	g.UpdateEnemies()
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
	ebitenutil.DebugPrint(screen, fmt.Sprint("cam=", g.cameraPos, " fps=", math.Floor(ebiten.ActualFPS()),
		" player:", g.player.box.pos, ",", g.player.DebugStateStr()))

	// Draw boxes
	for _, box := range g.level.boxes {
		box.Draw(g, screen)
	}

	g.DrawEnemies(screen)

	g.player.Draw(g, screen)

	g.DrawBullets(screen)

	g.cameraPos = &vector2.Vector2{g.player.box.pos.X - ScreenWidth/2, g.player.box.pos.Y - ScreenHeight/2}

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) GetPlayerCollisions(box1 *Box) []*Box {
	results := make([]*Box, 0)
	collided := false
	for _, box2 := range g.level.boxes {
		box2.debugColl = false
		if o := box2.Overlaps(box1); o {
			box2.debugColl = true
			results = append(results, box2)
			collided = true
		}
	}

	Assert(!collided || len(results) > 0)
	return results
}

func (g *Game) DebugInputs() bool {

	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) {
		g.cameraPos.X -= 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) {
		g.cameraPos.X += 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
		g.cameraPos.Y -= 10
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
		g.cameraPos.Y += 10
	}

	// Add restart functionality
	if ebiten.IsKeyPressed(ebiten.KeyR) {
		*g = *NewGame()
		return true
	}

	if ebiten.IsKeyPressed(ebiten.KeyF1) {
		g.debugSlowdown = 100
		g.stopped = false
	}

	if ebiten.IsKeyPressed(ebiten.KeyF2) {
		g.debugSlowdown = 0
		g.stopped = false
	}

	if g.debugSlowdown != 0 {
		g.skipCounter = (g.skipCounter + 1) % g.debugSlowdown
	} else {
		g.skipCounter = 0
	}
	if g.skipCounter != 0 || g.stopped {
		return true
	}

	return false
}

func (g *Game) BoxCollisionShortestDistance(box *Box) {

}

func (g *Game) UpdateBoxes() {
	l := 1000
	if g.level.boxes != nil {
		l = len(g.level.boxes)
	}
	newBoxes := make([]*Box, l)
	for _, box := range g.level.boxes {
		if box == nil {
			continue
		}

		if box.health <= 0 {
			if box.tt.HasFlag(TTF_DestroysIntoStairs) {
				newBoxes = append(newBoxes, box.WithTT(stairs))
			}
			continue

		}

		newBoxes = append(newBoxes, box)
	}

	g.level.boxes = newBoxes
}
