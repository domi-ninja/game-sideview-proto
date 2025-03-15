package shooter

import (
	"fmt"
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"image/color"
	"math"
	"time"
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

	cameraSpeed = 10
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

	boxes     [][]*OptGridCell
	cameraPos *vector2.Vector2

	debugTimes               DebugTimes
	actorCollisionDebugBoxes []*Box
}

type DebugTimes struct {
	time1_bulletHolder_clean time.Duration
	time2_UpdatePlayer       time.Duration
	time3_UpdateBullets      time.Duration
	time4_UpdateBoxes        time.Duration
	time5_UpdateEnemies      time.Duration
}

type OptGridCell struct {
	level *Level
	hit   bool
}

func HandlePlayerInput() {}

func NewGame() *Game {

	// Create level layout with tiles
	//level := NewLevel(LevelWidth, LevelHeight)
	level := LevelFromImage("levels/1.png")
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

	start := time.Now()
	g.bulletsHolder.Clean()
	time1_bulletHolder_clean := time.Since(start)
	start = time.Now()
	// Update mouse position
	mouseX, mouseY := ebiten.CursorPosition()
	g.mouse = vector2.Vector2{float64(mouseX), float64(mouseY)}
	Assert(g.player.box.pos.X != 0)
	g.player.UpdatePlayer(g)
	time2_UpdatePlayer := time.Since(start)
	start = time.Now()
	g.UpdateBullets()
	time3_UpdateBullets := time.Since(start)
	start = time.Now()
	//g.UpdateBoxes()
	time4_UpdateBoxes := time.Since(start)
	start = time.Now()
	//g.UpdateEnemies()
	time5_UpdateEnemies := time.Since(start)
	start = time.Now()

	g.debugTimes.time1_bulletHolder_clean = time1_bulletHolder_clean
	g.debugTimes.time2_UpdatePlayer = time2_UpdatePlayer
	g.debugTimes.time3_UpdateBullets = time3_UpdateBullets
	g.debugTimes.time4_UpdateBoxes = time4_UpdateBoxes
	g.debugTimes.time5_UpdateEnemies = time5_UpdateEnemies
	return nil
}

var colorBullet = randomColor(0xff)
var colorPlayer = randomColor(0xff)
var colorLine = randomColor(0xff)
var bgColor = randomColor(0x44)

func (g *Game) Draw(screen *ebiten.Image) {
	//g.cameraPos = &vector2.Vector2{g.player.box.pos.X - ScreenWidth/2, g.player.box.pos.Y - ScreenHeight/2}

	screen.Fill(bgColor)
	ebitenutil.DebugPrint(screen, fmt.Sprint("cam=", g.cameraPos, " fps=", math.Floor(ebiten.ActualFPS()),
		" player:", g.player.box.pos, ",", g.player.DebugStateStr(),
		"\ntime1_bulletHolder_clean:", g.debugTimes.time1_bulletHolder_clean.Milliseconds(),
		"\ntime2_UpdatePlayer:", g.debugTimes.time2_UpdatePlayer.Milliseconds(),
		"\ntime3_UpdateBullets:", g.debugTimes.time3_UpdateBullets.Milliseconds(),
		"\ntime4_UpdateBoxes:", g.debugTimes.time4_UpdateBoxes.Milliseconds(),
		"\ntime5_UpdateEnemies:", g.debugTimes.time5_UpdateEnemies.Milliseconds()))

	g.DrawLevel(screen)

	g.DrawEnemies(screen)

	g.player.Draw(g, screen)

	g.DrawBullets(screen)

	//g.DrawDebug(screen)

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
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
	//l := 1000
	//if g.level.tiles != nil {
	//	l = len(g.level.tiles)
	//}
	//newBoxes := make([]*Box, l)
	//for _, box := range g.level.tiles {
	//	if box == nil {
	//		continue
	//	}
	//
	//	if box.health <= 0 {
	//		if box.tt.HasFlag(TTF_DestroysIntoStairs) {
	//			newBoxes = append(newBoxes, box.WithTT(stairs))
	//		}
	//		continue
	//
	//	}
	//
	//	newBoxes = append(newBoxes, box)
	//}
	//
	//g.level.tiles = newBoxes
}

func (g *Game) DrawDebug(screen *ebiten.Image) {
	col := &color.RGBA{255, 0, 129, 255}
	for _, debug := range g.actorCollisionDebugBoxes {
		g.DrawStrokeBox(screen, debug, 1, col, false)
	}

	g.actorCollisionDebugBoxes = make([]*Box, 0)
}

func (g *Game) DrawLevel(screen *ebiten.Image) {

	bounds := g.CamBounds()
	bx1 := bounds.Start().X
	by1 := bounds.Start().Y
	bx2 := bounds.End().X
	by2 := bounds.End().Y

	// Draw tiles
	for x := 0; x < g.level.width; x++ {
		for y := 0; y < g.level.height; y++ {
			box := g.level.tiles[x][y]
			if box != nil {
				if box.pos.X < bx1 ||
					box.pos.Y < by1 ||
					box.pos.X > bx2 ||
					box.pos.Y > by2 {
					continue
				}
				g.DrawTile(screen, box, false)
			}
		}
	}
}

func (g *Game) CamBounds() *Box {
	return NewBox(
		*g.cameraPos.Add(&vector2.Vector2{
			float64(ScreenWidth)*0.5 + 20,
			float64(ScreenHeight)*0.5 + 20,
		}),
		vector2.Vector2{
			float64(ScreenWidth) - 200,
			float64(ScreenHeight) - 200,
		},
	)
}
