package shooter

import (
	"log"
	"math"
	"os"
	"runtime/pprof"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/jakecoffman/cp/v2"
	"github.com/jakecoffman/cpebiten"
)

const (
	ScreenWidth     = 1520
	ScreenHeight    = 880
	playerSizeX     = 20
	playerSizeY     = 40
	fireDelayFrames = 2
	playerSpeed     = .5
	gravity         = 1
	jumpForce       = -10.0
	ticksPerSecond  = 180
)

// Game is provided as a convenience for the examples since they all share similar logic.
type Game struct {
	level *Level

	// Space holds all of the shapes and bodies
	Space *cp.Space

	// TicksPerSecond is the fixed physics tick rate. Set it higher if objects are going
	// through each other at the cost of higher CPU usage.
	TicksPerSecond float64

	// Accumulator shows the remaining time from the physics tick.
	Accumulator float64
	lastTime    float64

	mouseBody  *cp.Body
	mouseJoint *cp.Constraint
	touches    map[ebiten.TouchID]*touchInfo

	// FixedUpdate is an optional callback that is called when a fixed update occurs.
	FixedUpdate func()

	player *cp.Shape
}

// type Game struct {
// 	physics *cpebiten.Game
// 	player  *Player
// 	bullets []*Bullet
// 	level   *Level
// }

func NewGame() *Game {

	space := cp.NewSpace()
	space.SetGravity(cp.Vector{0, 60})

	container := space.AddBody(cp.NewKinematicBody())
	// container.SetAngularVelocity(0.4)
	container.SetPosition(cp.Vector{0, 0})

	level := LevelFromImage("levels/1.png")
	padding := 0.
	w := float64(level.width)*BoxSize + padding*2
	h := float64(level.height)*BoxSize + padding*2
	a := cp.Vector{-padding, -padding}
	b := cp.Vector{w, -padding}
	c := cp.Vector{w, h}
	d := cp.Vector{-padding, h}

	cpebiten.AddWall(space, container, a, b, 1)
	cpebiten.AddWall(space, container, b, c, 1)
	floor := cpebiten.AddWall(space, container, c, d, 1)
	cpebiten.AddWall(space, container, d, a, 1)

	player := cpebiten.AddSegment(space, cp.Vector{w * 0.5, h * 0.5}, 1., 10., 10.)

	// Create level layout with boxes
	level.GenerateBoxes(space, floor)
	log.Print(floor)

	return &Game{
		player:         player,
		Space:          space,
		TicksPerSecond: ticksPerSecond,
		mouseBody:      cp.NewKinematicBody(),
		touches:        map[ebiten.TouchID]*touchInfo{},
		FixedUpdate:    func() {},
	}
}

type Tile struct {
}

type CollResult struct {
	box Box
}

var colorBullet = randomColor(0xff)
var colorPlayer = randomColor(0xff)
var colorLine = randomColor(0xff)
var bgColor = randomColor(0x44)

// func (g *Game) Draw(screen *ebiten.Image) {

// 	ebitenutil.DebugPrint(screen, fmt.Sprintf("dwdw"))

// 	screen.Fill(bgColor)
// 	// Draw boxes
// 	for _, box := range g.level.boxes {
// 		if box.topColl {
// 			ebitenutil.DrawRect(screen, box.X, box.Y, BoxSize, BoxSize, color.RGBA{0xff, 0, 0, 0xff})
// 		} else if box.botColl {
// 			ebitenutil.DrawRect(screen, box.X, box.Y, BoxSize, BoxSize, color.RGBA{0xff, 0, 0xff, 0xff})
// 		} else {
// 			ebitenutil.DrawRect(screen, box.X, box.Y, BoxSize, BoxSize, box.color)
// 		}
// 	}

// 	// Draw player
// 	ebitenutil.DrawRect(screen, g.player.newX-playerSizeX/2, g.player.newY-playerSizeY/2, playerSizeX, playerSizeY, color.RGBA{0xff, 0xaa, 0x00, 0xff})
// 	ebitenutil.DrawRect(screen, g.player.x-playerSizeX/2, g.player.y-playerSizeY/2, playerSizeX, playerSizeY, colorPlayer)
// 	ebitenutil.DrawLine(screen, g.player.x, g.player.y, g.player.x+g.player.velX*5, g.player.y+g.player.velY*5, color.RGBA{0xff, 0xff, 0xff, 0xff})

// 	// Draw aim line
// 	ebitenutil.DrawLine(screen, g.player.x, g.player.y,
// 		g.player.x+math.Cos(g.player.angle)*3000,
// 		g.player.y+math.Sin(g.player.angle)*3000, colorLine)

// 	// Draw bullets
// 	for _, bullet := range g.bullets {
// 		ebitenutil.DrawLine(screen, bullet.prevX, bullet.prevY, bullet.x, bullet.y, colorBullet)
// 		if !bullet.destroyed {
// 			ebitenutil.DrawCircle(screen, bullet.x, bullet.y, 3, colorBullet)
// 		} else {
// 			ebitenutil.DrawCircle(screen, bullet.x, bullet.y, 30, colorBullet)
// 		}
// 	}

// }

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) Update() error {

	// Add restart functionality
	if ebiten.IsKeyPressed(ebiten.KeyR) {
		*g = *NewGame()
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF10) {
		os.Exit(0)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyP) {
		if !profiling {
			f, err := os.Create("profile")
			if err != nil {
				log.Fatal(err)
			}
			profile = f
			if err := pprof.StartCPUProfile(profile); err != nil {
				log.Fatal(err)
			}
		} else {
			pprof.StopCPUProfile()
			profile.Close()
		}
		profiling = !profiling
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyV) {
		ebiten.SetVsyncEnabled(vsync)
		vsync = !vsync
	}

	// web stuff
	for _, id := range inpututil.JustPressedTouchIDs() {
		x, y := ebiten.TouchPosition(id)
		touchPos := cp.Vector{float64(x), float64(y)}

		body := cp.NewKinematicBody()
		body.SetPosition(touchPos)
		touch := &touchInfo{
			id:    id,
			body:  body,
			joint: handleGrab(g.Space, touchPos, body),
		}
		g.touches[id] = touch
	}
	for id, touch := range g.touches {
		if touch.joint != nil && inpututil.IsTouchJustReleased(id) {
			g.Space.RemoveConstraint(touch.joint)
			touch.joint = nil
			delete(g.touches, id)
		} else {
			x, y := ebiten.TouchPosition(id)
			touchPos := cp.Vector{float64(x), float64(y)}
			// calculate velocity so the object goes as fast as the touch moved
			newPoint := touch.body.Position().Lerp(touchPos, 0.25)
			touch.body.SetVelocityVector(newPoint.Sub(touch.body.Position()).Mult(60.0))
			touch.body.SetPosition(newPoint)
		}
	}

	// mouse stuff
	x, y := ebiten.CursorPosition()
	if x >= 0 && y >= 0 { // fixes weird mouse stuff on mac
		mouse := cp.Vector{float64(x), float64(y)}

		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			g.mouseJoint = handleGrab(g.Space, mouse, g.mouseBody)
		}
		if g.mouseJoint != nil && inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
			g.Space.RemoveConstraint(g.mouseJoint)
			g.mouseJoint = nil
		}
		// calculate velocity so the object goes as fast as the mouse moved
		newPoint := g.mouseBody.Position().Lerp(mouse, 0.25)
		g.mouseBody.SetVelocityVector(newPoint.Sub(g.mouseBody.Position()).Mult(60.0))
		g.mouseBody.SetPosition(newPoint)
	}

	g.PhysicsTick()

	return nil
}

func (g *Game) PhysicsTick() {
	newTime := float64(time.Now().UnixNano()) / 1.e9
	frameTime := newTime - g.lastTime
	const maxUpdate = .25
	if frameTime > maxUpdate {
		frameTime = maxUpdate
	}
	g.lastTime = newTime
	g.Accumulator += frameTime

	//if !do {
	//	return
	//}

	dt := 1. / g.TicksPerSecond
	for g.Accumulator >= dt {
		g.FixedUpdate()
		g.Space.Step(dt)
		g.Accumulator -= dt
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.PhysicsTick()

	opts := cpebiten.NewDrawOptions(screen)
	cp.DrawSpace(g.Space, opts)
	opts.Flush()

}

var GrabbableMaskBit uint = 1 << 31

var Grabbable = cp.ShapeFilter{
	cp.NO_GROUP, GrabbableMaskBit, GrabbableMaskBit,
}
var NotGrabbable = cp.ShapeFilter{
	cp.NO_GROUP, ^GrabbableMaskBit, ^GrabbableMaskBit,
}

func handleGrab(space *cp.Space, pos cp.Vector, touchBody *cp.Body) *cp.Constraint {
	const radius = 5.0 // make it easier to grab stuff
	info := space.PointQueryNearest(pos, radius, Grabbable)

	// avoid infinite mass objects
	if info.Shape != nil && info.Shape.Body().Mass() < math.MaxFloat64 {
		var nearest cp.Vector
		if info.Distance > 0 {
			nearest = info.Point
		} else {
			nearest = pos
		}

		// create a joint between the invisible mouse body and the shape
		body := info.Shape.Body()
		joint := cp.NewPivotJoint2(touchBody, body, cp.Vector{}, body.WorldToLocal(nearest))
		joint.SetMaxForce(50000)
		joint.SetErrorBias(math.Pow(1.0-0.15, 60.0))
		space.AddConstraint(joint)
		return joint
	}

	return nil
}

type touchInfo struct {
	id    ebiten.TouchID
	body  *cp.Body
	joint *cp.Constraint
}

var profiling, vsync bool
var profile *os.File
