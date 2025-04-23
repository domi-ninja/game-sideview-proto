package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"image/color"
	"math"
)

var _ PlayerI = &Npc{}

type Npc struct {
	color   *color.RGBA
	faction int
	aim     *vector2.Vector2
	actor   *Actor

	gun      *GunType
	shotCool int
	pather   *Pather
	gfx      *PlayerGfx
}

func (p *Npc) Pather() *Pather {
	Assert(p.pather != nil)
	return p.pather
}

func (p *Npc) DebugStateStr() string {
	//TODO implement me
	panic("implement me")
}

func NewNpc(spawnPos vector2.Vector2, npcType *NpcType) *Npc {
	p := &Npc{
		color: &colorPlayer,
		//vel:       &vector2.Vector2{0, 0},
		gun:     npcType.GunType,
		faction: npcType.Faction,
		aim:     &vector2.Vector2{0, 0},
		actor: NewActor(*NewBox(
			*spawnPos.Add(&vector2.Vector2{0, -playerSizeY * 0.5}),
			vector2.Vector2{playerSizeX, playerSizeY},
		)),
		gfx: NewPlayerGfx(npcType.Gfx),
	}

	Assert(p.actor.pos.X != 0)

	return p
}

func (p *Npc) Actor() *Actor {
	return p.actor
}

func (p *Npc) Update(g *Game) {

	p.SteerActorByPath(g)

	p.actor.ApplyInputs()
	p.actor.ApplyGravity(g)

	againstBoxes := p.actor.GetBoxCollisions(g, &vector2.Vector2{p.actor.Vel.X, p.actor.Vel.Y})
	p.actor.runCollision(g, againstBoxes)

	p.actor.pos = p.actor.pos.Add(p.actor.Vel)
}

func (p *Npc) Draw(g *Game, screen *ebiten.Image) {

	//g.DrawFilledBox(screen, p.actor.Box, *p.color, false)

	Assert(!math.IsNaN(p.actor.pos.X))

	// Draw aim line
	g.DrawLine(screen, p.actor.pos.X, p.actor.pos.Y,
		p.actor.pos.X+p.aim.X, p.actor.pos.Y+p.aim.Y, 2., &colorLine, true)

	if g.Debug.patherDebugModePath {
		for _, c := range p.actor.Corners() {
			g.DrawLine(screen, c.X, c.Y, c.X+p.actor.Vel.X, c.Y+p.actor.Vel.Y, 1.,
				rgba(0xff00ff), false)
		}
		g.DrawLine(screen, p.actor.pos.X, p.actor.pos.Y, p.pather.target.X, p.pather.target.Y, 1,
			rgba(0x00ffff), true)
	}

	p.actor.Draw(g, screen, p.gfx)

	p.pather.DrawDebug(g)
}

func (p *Npc) ScreencordsVector(g *Game, toScreenPos *vector2.Vector2) (dx, dy float64) {

	// Calculate player angle based on toScreenPos position
	dx = float64(toScreenPos.X) - p.actor.pos.X + g.cameraPos.X
	dy = float64(toScreenPos.Y) - p.actor.pos.Y + g.cameraPos.Y
	return dx, dy
}

func (p *Npc) Gun() *GunType {
	return p.gun
}

func (p *Npc) SteerActorByPath(g *Game) {
	reachedBox := NewBox(
		vector2.Vector2{
			p.actor.pos.X,
			p.actor.End().Y + BoxSize,
		},
		vector2.Vector2{
			BoxSize * 3,
			BoxSize * 3,
		},
	)
	g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, NewDebugCollBox(
		reachedBox,
		rgba(0xaaaaff),
	))
	p.actor.jumping, p.actor.dropping, p.actor.left, p.actor.right = p.pather.ExecuteGetSteer(reachedBox)

}
