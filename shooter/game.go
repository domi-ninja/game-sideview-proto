package shooter

import (
	"bytes"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image/color"
	"log"
	"time"

	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	ScreenWidth          = 1600
	ScreenHeight         = 800
	playerSizeX          = 30
	playerSizeY          = 40
	playerSpeedX         = 5
	gravity              = 1
	playerJumpVelocityY  = -15.0
	playerSpeedXSlowdown = 0.8

	bounceFactorX   = 0.5
	playerFrictionX = 0.95
	BoxSize         = 10

	LevelWidth  = 100
	LevelHeight = 100

	cameraSpeed      = 10
	levelDrawPadding = 10
)

type DebugCollBox struct {
	*Box
	color *color.RGBA
}

func NewDebugCollBox(box *Box, col *color.RGBA) *DebugCollBox {
	return &DebugCollBox{
		Box:   box,
		color: col,
	}
}

type Game struct {
	level         *Level
	bulletsHolder *EntityHolder[Bullet]
	mouse         vector2.Vector2
	skipCounter   int
	stopped       bool
	debugSlowdown int
	Holder        *EntityHolder[Player]

	boxes     [][]*OptGridCell
	cameraPos *vector2.Vector2

	actorCollisionDebugBoxes []*DebugCollBox
	debugTimes               *DebugTimes

	font *text.GoTextFace

	playerHolder           *EntityHolder[PlayerI]
	player                 PlayerI
	debugText              bool
	debugLines             []*debugLine
	patherDebugModeVisited bool
	patherDebugModeValid   bool
	patherDebugModePath    bool
}

type DebugTimes struct {
	time1_bulletHolder_clean int64
	time2_UpdatePlayer       int64
	time3_UpdateBullets      int64
	time4_UpdateBoxes        int64
	time5_UpdateEnemies      int64
}

type OptGridCell struct {
	level *Level
	hit   bool
}

func NewGame() *Game {

	// Create level layout with tiles
	//level := NewLevel(LevelWidth, LevelHeight)
	//Assert(player.Actor().pos.X != 0)
	g := &Game{
		bulletsHolder: NewEntityHolder[Bullet](),
		playerHolder:  NewEntityHolder[PlayerI](),

		cameraPos: &vector2.Vector2{0, 1000},

		debugTimes: &DebugTimes{},
	}

	g.level = LevelFromImage("1", g)
	var player PlayerI = NewPlayer(*g.level.spawns[SPAWN_DEFENDER][0])
	g.player = player
	g.playerHolder.AddEntity(&player)
	g.level.spawnNpcs("1", g)

	g.LoadFonts()
	return g
}

func (g *Game) LoadFonts() {
	fontSrc, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))
	if err != nil {
		log.Fatal(err)
	}

	g.font = &text.GoTextFace{
		Source: fontSrc,
		Size:   10,
	}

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

	start = time.Now()
	g.UpdateBullets()
	time3_UpdateBullets := time.Since(start)
	start = time.Now()
	//g.UpdateBoxes()
	time4_UpdateBoxes := time.Since(start)
	start = time.Now()
	g.UpdatePlayers()
	time5_UpdatePlayers := time.Since(start)
	start = time.Now()

	g.debugTimes = &DebugTimes{}
	g.debugTimes.time1_bulletHolder_clean = time1_bulletHolder_clean.Milliseconds()
	g.debugTimes.time3_UpdateBullets = time3_UpdateBullets.Milliseconds()
	g.debugTimes.time4_UpdateBoxes = time4_UpdateBoxes.Milliseconds()
	g.debugTimes.time5_UpdateEnemies = time5_UpdatePlayers.Milliseconds()

	return nil
}

var colorBullet = *rgba(0xffff00)
var colorPlayer = randomColor(0xff)
var colorLine = randomColor(0xff)
var bgColor = randomColor(0x44)

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) DebugInputs() bool {

	if inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		g.patherDebugModeVisited = !g.patherDebugModeVisited
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF3) {
		g.patherDebugModeValid = !g.patherDebugModeValid
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF1) {
		g.patherDebugModePath = !g.patherDebugModePath
	}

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

	if ebiten.IsKeyPressed(ebiten.KeyF5) {
		g.debugSlowdown = 100
		g.stopped = false
	}

	if ebiten.IsKeyPressed(ebiten.KeyF6) {
		g.debugSlowdown = 0
		g.stopped = false
	}

	if ebiten.IsKeyPressed(ebiten.KeyF7) {
		g.debugText = !g.debugText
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

func (g *Game) UpdatePlayers() {
	for _, p := range g.playerHolder.entities {
		if p.data == nil {
			continue
		}
		(*p.data).Update(g)
	}
}
