package shooter

import (
	"context"
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/qmuntal/stateless"
	"log"
	"math"
)

type Player struct {
	shotCool float64
	grounded bool

	onInput      func()
	stateMachine *stateless.StateMachine
	vel          *vector2.Vector2
	box          *Box
}

const bounceFactorX = 0.5
const playerFrictionX = 0.95

func NewPlayer() *Player {
	p := &Player{
		box: NewBox(
			vector2.Vector2{
				ScreenWidth / 4,
				100,
			},
			vector2.Vector2{playerSizeX, playerSizeY},
			colorPlayer,
		),
		vel: &vector2.Vector2{0, 0},
	}

	Assert(p.box.pos.X != 0)

	p.stateMachine = p.NewPlayerStateMachine()

	return p
}

func (p *Player) UpdatePlayer(g *Game) {

	log.Print("update1 ", p.box.pos)

	Assert(p.box.pos.X != 0)
	Assert(p.vel.X != math.NaN())

	pState := p.State()

	if pState.grounded {
	} else {
		// Apply gravity and vertical movement
		p.vel.Y += gravity
	}

	var movedBox = p.box.Clone()

	//steps := int(math.Ceil(math.Max(p.vel.Y/float64(BoxSize), p.vel.X/float64(BoxSize)))) + 1

	//for step := 0; step < steps; step++ {
	//	f := (float64(step) + 1) / float64(steps)

	f := 1.
	movedBox.pos = p.box.pos.Add(&vector2.Vector2{
		p.vel.X * f,
		p.vel.Y * f,
	})

	coll, _ := g.GetBoxCollisions(movedBox)

	if coll {
		p.vel = &vector2.Vector2{-bounceFactorX * p.vel.X, 0}
	} else {
		p.box.pos = movedBox.pos
	}

	legBox := p.box.Clone()
	legBox.pos.Y += 2
	legColl, _ := g.GetBoxCollisions(legBox)
	if !legColl {
		p.stateMachine.Fire(ptNoground)
	} else {
		p.stateMachine.Fire(ptGround)
	}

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
		p.vel.X -= playerSpeedX
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		p.vel.X += playerSpeedX
	}
	p.vel.X *= playerFrictionX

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

	p.box.Draw(screen)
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

func (p *Player) State() PlayerState {
	s, err := p.stateMachine.State(context.Background())
	Assert(err == nil)
	s2, ok := s.(PlayerState)
	Assert(ok)
	return s2
}
