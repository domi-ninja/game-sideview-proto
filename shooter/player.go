package shooter

import (
	"context"
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qmuntal/stateless"
	"image/color"
	"math"
)

var _ PlayerI = &Player{}

type Player struct {
	shotCool int

	onInput      func()
	stateMachine *stateless.StateMachine
	//vel          *vector2.Vector2
	gun     *GunType
	faction int
	color   *color.RGBA
	aim     *vector2.Vector2

	actor *Actor
	gfx   *PlayerGfx
}

func (p *Player) Pather() *Pather {
	//TODO implement me
	return nil
}

func (p *Player) Gun() *GunType {
	return p.gun
}

func (p *Player) Actor() *Actor {
	return p.actor
}

//func NewEnemy(pos vector2.Vector2) *Player {
//	p := &Player{
//		box: NewBox(
//			pos,
//			vector2.Vector2{playerSizeX, playerSizeY},
//			colorPlayer,
//			TT{
//				health: 1,
//			},
//		),
//		vel: &vector2.Vector2{0, 0},
//		gun: GunTypes[0],
//	}
//	return p
//}

func NewPlayer(spawnPos vector2.Vector2) *Player {
	p := &Player{
		color: &colorPlayer,
		//vel:       &vector2.Vector2{0, 0},
		gun:     GunTypes[0],
		faction: 1,
		aim:     &vector2.Vector2{0, 0},
		actor: NewActor(*NewBox(
			spawnPos,
			vector2.Vector2{playerSizeX, playerSizeY},
		)),

		gfx: NewPlayerGfx("human1"),
	}

	Assert(p.actor.pos.X != 0)

	p.stateMachine = p.NewPlayerStateMachine()

	return p
}

func (p *Player) Update(g *Game) {

	g.HandleInputDirect(p)

	p.actor.ApplyInputs()
	p.actor.ApplyGravity(g)

	againstBoxes := p.actor.GetBoxCollisions(g, &vector2.Vector2{p.actor.Vel.X, p.actor.Vel.Y})
	p.actor.runCollision(g, againstBoxes)

	p.actor.pos = p.actor.pos.Add(p.actor.Vel)

	if p.shotCool > 0 {
		p.shotCool--
		return
	}
}

func (p *Player) Draw(g *Game, screen *ebiten.Image) {

	//g.DrawFilledBox(screen, p.actor.Box, *p.color, false)

	Assert(!math.IsNaN(p.actor.pos.X))

	// Draw aim line
	g.DrawLine(screen, p.actor.pos.X, p.actor.pos.Y,
		p.actor.pos.X+p.aim.X, p.actor.pos.Y+p.aim.Y, 2., &colorLine, true)

	//// debug coll draw
	//for _, c := range p.actor.Corners() {
	//	g.DrawLine(screen, c.X, c.Y, c.X+p.actor.Vel.X, c.Y+p.actor.Vel.Y, 1., rgba(0xff00ff), false)
	//}

	start := p.actor.Start()
	start = *start.Add(&vector2.Vector2{-14, -8})
	if !p.actor.grounded {
		g.DrawImage(screen, p.gfx.Image(PlayerAnimation_jumping, 1), start, p.actor.lastLeft)
	} else {
		if math.Abs(p.actor.Vel.X) < 0.2 {
			if p.actor.dropping {
				g.DrawImage(screen, p.gfx.Image(PlayerAnimation_crouching, 1), start, p.actor.lastLeft)
			} else {
				g.DrawImage(screen, p.gfx.Image(PlayerAnimation_idle, 1), start, p.actor.lastLeft)
			}
		} else {
			g.DrawImage(screen, p.gfx.Image(PlayerAnimation_run, math.Abs(p.actor.Vel.X)/playerSpeedX), start, p.actor.lastLeft)
		}
	}

}

func (p *Player) ScreencordsVector(g *Game, toScreenPos *vector2.Vector2) (dx, dy float64) {

	// Calculate player angle based on toScreenPos position
	dx = float64(toScreenPos.X) - p.actor.pos.X + g.cameraPos.X
	dy = float64(toScreenPos.Y) - p.actor.pos.Y + g.cameraPos.Y
	return dx, dy
}

func (p *Player) State() PlayerState {
	s, err := p.stateMachine.State(context.Background())
	Assert(err == nil)
	s2, ok := s.(PlayerState)
	Assert(ok)
	return s2
}

func (p *Player) Shoot(g *Game) {
	if p.shotCool > 0 {
		return
	}
	p.shotCool = p.gun.cooldown
	angle := math.Atan2(p.aim.X, -p.aim.Y)
	g.SpawnBullet(*p.actor.pos, angle, p.faction, p.gun)
}
