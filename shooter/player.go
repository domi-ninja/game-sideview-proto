package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/qmuntal/stateless"
	"math"
)

type Player struct {
	shotCool float64
	grounded bool

	newX, newY float64

	onInput      func()
	stateMachine *stateless.StateMachine
	vel          *vector2.Vector2
	box          *Box
}

const (
	idle = iota
	moving
)

func NewPlayer() *Player {

	p := &Player{
		box: NewBox(
			vector2.Vector2{
				ScreenWidth / 4,
				ScreenHeight - 100,
			},
			vector2.Vector2{playerSizeX, playerSizeY},
			colorPlayer,
		),
		vel: vector2.New(0, 0),
	}

	p.stateMachine = p.NewPlayerStateMachine()

	return p
}

func (p *Player) NewPlayerStateMachine() *stateless.StateMachine {
	sm := stateless.NewStateMachine(idle)
	//sm.Configure(idle).Permit(p.onInput, moving)

	//sm.Configure(stateRinging).
	//	OnEntryFrom(triggerCallDialed, func(_ context.Context, args ...any) error {
	//		onDialed(args[0].(string))
	//		return nil
	//	}).
	//	Permit(triggerCallConnected, stateConnected)
	//
	//sm.Configure(stateConnected).
	//	OnEntry(func(_ context.Context, _ ...any) error {
	//		startCallTimer()
	//		return nil
	//	}).
	//	OnExit(func(_ context.Context, _ ...any) error {
	//		stopCallTimer()
	//		return nil
	//	}).
	//	Permit(triggerLeftMessage, stateOffHook).
	//	Permit(triggerPlacedOnHold, stateOnHold)
	//
	//// ...

	//sm.Fire(triggerCallDialed, "qmuntal")
	return sm
}

func (p *Player) UpdatePlayer(g *Game) {

	// Apply gravity and vertical movement
	p.vel.Y += gravity
	// Box collision detection
	p.grounded = false

	var newX float64
	var newY float64

	steps := int(math.Ceil(math.Max(p.vel.Y/float64(BoxSize), p.vel.X/float64(BoxSize))))

	for step := 0; step < steps; step++ {
		f := (float64(step) + 1) / float64(steps)

		newY = p.box.pos.Y + p.vel.Y*f
		newX = p.box.pos.X + p.vel.X*f

		p.newY = newY
		p.newX = newX

		coll := false

		for _, box := range g.level.boxes {
			box.debugColl = false
			if box.Overlaps(p.box) {
				box.debugColl = true
				coll = true
			}
		}

		if coll {
			break
		}
	}

	p.box.pos.X = newX
	p.box.pos.Y = newY

	p.HandleInputDirect(g)

}

func (p *Player) HandleInputDirect(g *Game) {
	//// Jump when space is pressed and player is grounded
	//if ebiten.IsKeyPressed(ebiten.KeySpace) && player.grounded {
	//	p.vel.Y = jumpForce
	//	p.grounded = false
	//}

	// Horizontal movement
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		p.vel.X -= playerSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		p.vel.X += playerSpeed
	}
	p.vel.X *= 0.9

	// Update shooting with delay
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && p.shotCool <= 0 {
		angle := p.Angle(g.mouse)
		g.SpawnBullet(p.box.pos.X, p.box.pos.Y, angle)
		p.shotCool = fireDelayFrames
	}
	if p.shotCool > 0 {
		p.shotCool--
	}
}

func (p *Player) Draw(g *Game, screen *ebiten.Image) {

	angle := p.Angle(g.mouse)

	p.box.Draw(g, screen)
	//ebitenutil.DrawRect(screen, , color.RGBA{0xff, 0xaa, 0x00, 0xff})
	//ebitenutil.DrawRect(screen, g.player.x-playerSizeX/2, g.player.y-playerSizeY/2, playerSizeX, playerSizeY, colorPlayer)
	//ebitenutil.DrawLine(screen, g.player.x, g.player.y, g.player.x+g.player.vel.X*5, g.player.y+g.player.vel.Y*5, color.RGBA{0xff, 0xff, 0xff, 0xff})

	// Draw aim line
	ebitenutil.DrawLine(screen, p.box.pos.X, p.box.pos.Y,
		g.player.box.pos.X+math.Cos(angle)*3000,
		g.player.box.pos.Y+math.Sin(angle)*3000, colorLine)

	g.DrawBullets(screen)
}

func (p *Player) Angle(toScreenPos vector2.Vector2) float64 {

	// Calculate player angle based on toScreenPos position
	dx := float64(toScreenPos.X) - p.box.pos.X
	dy := float64(toScreenPos.Y) - p.box.pos.Y
	return math.Atan2(dy, dx)
}
