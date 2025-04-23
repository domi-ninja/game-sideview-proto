package shooter

import (
	"context"
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qmuntal/stateless"
	"image/color"
	"math"
	"slices"
)

type Player struct {
	shotCool int
	grounded bool

	onInput      func()
	stateMachine *stateless.StateMachine
	//vel          *vector2.Vector2
	box       *Box
	gun       GunType
	faction   int
	color     *color.RGBA
	aim       *vector2.Vector2
	debugVel  *vector2.Vector2
	debugVel2 *vector2.Vector2
	dropping  bool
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
		box: NewBox(
			spawnPos,
			vector2.Vector2{playerSizeX, playerSizeY},
		),
		color: &colorPlayer,
		//vel:       &vector2.Vector2{0, 0},
		debugVel:  &vector2.Vector2{0, 0},
		debugVel2: &vector2.Vector2{0, 0},
		gun:       GunTypes[0],
		faction:   1,
		aim:       &vector2.Vector2{0, 0},
	}

	Assert(p.box.pos.X != 0)

	p.stateMachine = p.NewPlayerStateMachine()

	return p
}

func (p *Player) ResolveActorRectVsRect(g *Game, fTimeStep float64, r_static *Box) (collides bool) {

	var r_dynamic *Box = p.box

	contact_time := 0.0

	collides, _, contact_normal, contact_time := p.PlayerVsStaticRect(fTimeStep, r_static)
	if collides {
		if contact_normal.Y > 0 {
			r_dynamic.contact[0] = r_static
		} else {
			r_dynamic.contact[0] = nil
		}
		if contact_normal.X < 0 {
			r_dynamic.contact[1] = r_static
		} else {
			r_dynamic.contact[1] = nil
		}
		if contact_normal.Y < 0 {
			r_dynamic.contact[2] = r_static
		} else {
			r_dynamic.contact[2] = nil
		}
		if contact_normal.X > 0 {
			r_dynamic.contact[3] = r_static
		} else {
			r_dynamic.contact[3] = nil
		}

		velAbs := vector2.Vector2{
			math.Abs(p.debugVel.X),
			math.Abs(p.debugVel.Y),
		}
		p.debugVel = p.debugVel.Add(contact_normal.Mul(&velAbs).MulScalar(1. - contact_time))

		return true
	}

	return false
}

func (p *Player) PlayerVsStaticRect(fTimeStep float64, r_static *Box) (
	hit bool,
	contact_point *vector2.Vector2,
	contact_normal *vector2.Vector2,
	contact_time float64) {
	var r_dynamic = p.box
	//// Check if dynamic rectangle is actually moving - we assume rectangles are NOT in collision to start
	//if (r_dynamic->vel.x == 0 && r_dynamic->vel.y == 0)
	//return false;

	// Expand target rectangle by source dimensions
	expanded_target := r_static.Clone()
	//	expanded_target.pos =  r_static.pos - r_dynamic.size / 2;
	expanded_target.size = r_static.size.Add(r_dynamic.size) // + r_dynamic->size;

	hit, contact_point, contact_normal, contact_time = RayVsRect(
		r_dynamic.pos, p.debugVel.MulScalar(fTimeStep), expanded_target)
	if hit {
		hit = (contact_time >= 0.0 && contact_time < 1.0)
	} else {
		hit = false
	}

	return
}

func (p *Player) GetBoxCollisions(g *Game, paddingSpeed *vector2.Vector2) []*Box {
	result := []*Box{}
	inLevel, gridX, gridY := g.level.PosFromCoords(p.box.pos.X, p.box.pos.Y)
	if !inLevel {
		return result
	}
	playerBoxesWidth := int(math.Ceil(p.box.size.X / BoxSize * 0.5))
	playerBoxesHeight := int(math.Ceil(p.box.size.Y / BoxSize * 0.5))

	paddingYS := int(math.Min(0, math.Ceil(paddingSpeed.Y/float64(BoxSize))))
	paddingYE := int(math.Max(0, math.Ceil(paddingSpeed.Y/float64(BoxSize))))

	paddingXS := int(math.Min(0, math.Ceil(paddingSpeed.X/float64(BoxSize))))
	paddingXE := int(math.Max(0, math.Ceil(paddingSpeed.X/float64(BoxSize))))

	for x1 := -playerBoxesWidth - 1 + paddingXS; x1 < playerBoxesWidth*2+paddingXE; x1++ {
		for y1 := -playerBoxesHeight - 2 + paddingYS; y1 < playerBoxesHeight*2+1+paddingYE; y1++ {
			tile := g.level.GetBoxSafe(gridX+x1, gridY+y1)
			if tile != nil {
				if tile.tt.HasFlag(TTF_Air) {
					continue
				}
				if tile.tt.HasFlag(TTF_Stairs) && (tile.Start().Y < p.box.End().Y || p.dropping) {
					continue
				}
				result = append(result, tile.Box)
			}
		}
	}

	return result
}

func (p *Player) UpdatePlayer(g *Game) {

	if p.grounded {
		p.box.pos = p.box.pos.Add(&vector2.Vector2{0, -1.0 * float64(BoxSize)})
		g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, NewDebugCollBox(p.box,
			rgba(0xffffff)))
		p.debugVel = p.debugVel.Add(&vector2.Vector2{0, 1.0 * float64(BoxSize)})
	} else {
		p.debugVel = p.debugVel.Add(&vector2.Vector2{0, gravity})
	}
	g.HandleInputDirect(p)

	againstBoxes := p.GetBoxCollisions(g, &vector2.Vector2{p.debugVel.X, p.debugVel.Y})
	p.runCollision(g, againstBoxes)
	p.box.pos = p.box.pos.Add(p.debugVel)
	g.cameraPos = p.box.pos.Add(&vector2.Vector2{-ScreenWidth / 2, -ScreenHeight / 2})
}

func (p *Player) Draw(g *Game, screen *ebiten.Image) {

	g.DrawFilledBox(screen, p.box, *p.color, false)

	Assert(!math.IsNaN(p.box.pos.X))
	if p.box.pos.X > ScreenWidth || p.box.pos.Y > ScreenHeight || p.box.pos.X < 0 || p.box.pos.Y < 0 {
		g.DrawLine(screen, ScreenWidth/2, ScreenHeight/2, p.box.pos.X, p.box.pos.Y,
			2., rgba(0xff00ff), true)
	}
	// Draw aim line
	g.DrawLine(screen, p.box.pos.X, p.box.pos.Y,
		p.box.pos.X+p.aim.X, p.box.pos.Y+p.aim.Y, 2., &colorLine, true)

	// debug coll draw
	for _, c := range p.box.Corners() {
		g.DrawLine(screen, c.X, c.Y, c.X+p.debugVel.X, c.Y+p.debugVel.Y, 1., rgba(0xff00ff), false)
	}

}

func (p *Player) ScreencordsVector(g *Game, toScreenPos *vector2.Vector2) (dx, dy float64) {

	// Calculate player angle based on toScreenPos position
	dx = float64(toScreenPos.X) - p.box.pos.X + g.cameraPos.X
	dy = float64(toScreenPos.Y) - p.box.pos.Y + g.cameraPos.Y
	return dx, dy
}

func (p *Player) State() PlayerState {
	s, err := p.stateMachine.State(context.Background())
	Assert(err == nil)
	s2, ok := s.(PlayerState)
	Assert(ok)
	return s2
}

func (p *Player) SpawnBullet(g *Game, angle float64) {
	g.SpawnBullet(p.box.pos.X, p.box.pos.Y, angle, p.faction, p.gun)
}

type Coll struct {
	contact_time float64
	staticBox    *Box
}

func (p *Player) runCollision(g *Game, staticBoxes []*Box) {

	// Sort collisions in order of distance
	//t := 0
	//min_t := math.Inf(1)

	colls := make([]Coll, len(staticBoxes))

	p.grounded = false

	// Work out collision point, add it to vector along with staticBox ID
	for i, staticBox := range staticBoxes {
		//	staticBox, rgba(0xffaa00)))
		hit, contact_point, collision_norm, contact_time := p.PlayerVsStaticRect(1.0, staticBox)
		if hit {
			collAt := p.box.Clone()
			collAt.pos = contact_point
			//g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes,
			//	NewDebugCollBox(
			//		collAt,
			//		rgba(0xff00aa),
			//	),
			//)

			colls[i].contact_time = contact_time
			colls[i].staticBox = staticBox

			if collision_norm.Y == -1 {
				p.grounded = true
			}
		}

	}

	slices.SortFunc(colls, func(c1, c2 Coll) int {
		if c1.contact_time > c2.contact_time {
			return 1
		} else {
			return -1
		}
	})

	first := true
	// Now resolve the collision in correct order
	for _, coll := range colls {
		if coll.staticBox == nil {
			continue
		}
		//g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, NewDebugCollBox(coll.staticBox, rgba(0xffff00)))
		if first {
			first = false
			//g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, NewDebugCollBox(coll.staticBox, rgba(0xfffffff)))
		}
		p.ResolveActorRectVsRect(g, 1.0, coll.staticBox)
	}

	debugVel2Box := p.box.Clone()
	debugVel2Box.pos = debugVel2Box.pos.Add(p.debugVel2)
	//g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, NewDebugCollBox( debugVel2Box, rgba(0x00ff55)))

}
