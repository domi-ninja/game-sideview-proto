package shooter

import (
	"github.com/hajimehoshi/ebiten/v2"
	"log"
	"math"
	"slices"

	"github.com/deeean/go-vector/vector2"
)

type Actor struct {
	*Box
	Vel      *vector2.Vector2
	grounded bool
	dropping bool
	horzMove bool
	jumping  bool
	left     bool
	right    bool
	lastLeft bool
}

func NewActor(box Box) *Actor {
	return &Actor{
		Box: &box,
		Vel: &vector2.Vector2{},
	}
}

func (actor *Actor) ResolveActorRectVsRect(g *Game, fTimeStep float64, r_static *Box) (collides bool) {
	var r_dynamic *Box = actor.Box

	contact_time := 0.0

	collides, _, contact_normal, contact_time := actor.ActorVsStaticRect(fTimeStep, r_static)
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
			math.Abs(actor.Vel.X),
			math.Abs(actor.Vel.Y),
		}
		actor.Vel = actor.Vel.Add(contact_normal.Mul(&velAbs).MulScalar(1. - contact_time))

		return true
	}

	return false
}

func (actor *Actor) ActorVsStaticRect(fTimeStep float64, r_static *Box) (
	hit bool,
	contact_point *vector2.Vector2,
	contact_normal *vector2.Vector2,
	contact_time float64,
) {
	r_dynamic := actor.Box
	//// Check if dynamic rectangle is actually moving - we assume rectangles are NOT in collision to start
	//if (r_dynamic->vel.x == 0 && r_dynamic->vel.y == 0)
	//return false;

	// Expand target rectangle by source dimensions
	expanded_target := r_static.Clone()
	//	expanded_target.pos =  r_static.pos - r_dynamic.bulletSize / 2;
	expanded_target.size = r_static.size.Add(r_dynamic.size) // + r_dynamic->bulletSize;

	hit, contact_point, contact_normal, contact_time = RayVsRect(
		r_dynamic.pos, actor.Vel.MulScalar(fTimeStep), expanded_target)
	if hit {
		hit = (contact_time >= 0.0 && contact_time < 1.0)
	} else {
		hit = false
	}

	return
}

type Coll struct {
	contact_time float64
	staticBox    *Box
}

func (actor *Actor) GetBoxCollisions(g *Game, paddingSpeed *vector2.Vector2) []*Box {
	result := []*Box{}
	inLevel, gridX, gridY := g.level.PosFromCoords(actor.pos.X, actor.pos.Y)
	if !inLevel {
		return result
	}
	playerBoxesWidth := int(math.Ceil(actor.size.X / BoxSize * 0.5))
	playerBoxesHeight := int(math.Ceil(actor.size.Y / BoxSize * 0.5))

	paddingYS := int(math.Min(0, math.Ceil(paddingSpeed.Y/float64(BoxSize))))
	paddingYE := int(math.Max(0, math.Ceil(paddingSpeed.Y/float64(BoxSize))))

	paddingXS := int(math.Min(0, math.Ceil(paddingSpeed.X/float64(BoxSize))))
	paddingXE := int(math.Max(0, math.Ceil(paddingSpeed.X/float64(BoxSize))))

	for x1 := -playerBoxesWidth - 1 + paddingXS; x1 < playerBoxesWidth*2+paddingXE; x1++ {
		for y1 := -playerBoxesHeight - 2 + paddingYS; y1 < playerBoxesHeight*2+1+paddingYE; y1++ {
			tile := g.level.GetTileSafe(gridX+x1, gridY+y1)
			if tile != nil {
				if tile.tt.HasFlag(TTF_Air) {
					continue
				}
				if tile.tt.HasFlag(TTF_Stairs) && (tile.Start().Y < actor.End().Y || actor.dropping) {
					continue
				}
				result = append(result, tile.Box)
			}
		}
	}

	return result
}

func (actor *Actor) runCollision(g *Game, staticBoxes []*Box) {
	// Sort collisions in order of distance
	// t := 0
	// min_t := math.Inf(1)

	colls := make([]Coll, len(staticBoxes))

	actor.grounded = false

	// Work out collision point, add it to vector along with staticBox ID
	for i, staticBox := range staticBoxes {
		//	staticBox, rgba(0xffaa00)))
		hit, contact_point, collision_norm, contact_time := actor.ActorVsStaticRect(1.0, staticBox)
		if hit {
			collAt := actor.Box.Clone()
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
				actor.grounded = true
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
		// g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, NewDebugCollBox(coll.staticBox, rgba(0xffff00)))
		if first {
			first = false
			// g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, NewDebugCollBox(coll.staticBox, rgba(0xfffffff)))
		}
		actor.ResolveActorRectVsRect(g, 1.0, coll.staticBox)
	}
}

func (actor *Actor) TryJump() {
	log.Print("TryJump ", actor.grounded)
	if actor.grounded {
		actor.grounded = false
		actor.Vel = &vector2.Vector2{actor.Vel.X, -playerJumpVelocityY}
	}
}

func (actor *Actor) ApplyInputs() {
	if actor.left && actor.right {
	} else if actor.left {
		actor.Vel.X = -playerSpeedX
		actor.lastLeft = true
	} else if actor.right {
		actor.Vel.X = playerSpeedX
		actor.lastLeft = false
	} else {
		actor.Vel.X *= playerSpeedXSlowdown
	}

	if actor.jumping {
		actor.TryJump()
	}
}

func (actor *Actor) ApplyGravity(g *Game) {
	if actor.grounded {
		actor.pos = actor.pos.Add(&vector2.Vector2{0, -1.1 * float64(BoxSize)})
		if g.Debug.patherDebugModePath {
			g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, NewDebugCollBox(actor.Box,
				rgba(0xffffff)))
		}
		actor.Vel = actor.Vel.Add(&vector2.Vector2{0, 1.2 * float64(BoxSize)})
	} else {
		actor.Vel = actor.Vel.Add(&vector2.Vector2{0, gravity})
	}
}

func (actor *Actor) Draw(g *Game, screen *ebiten.Image, gfx *PlayerGfx) {
	start := actor.Start()
	start = *start.Add(&vector2.Vector2{-14, -8})
	if !actor.grounded {
		g.DrawImage(screen, gfx.Image(PlayerAnimation_jumping, 1), start, actor.lastLeft)
	} else {
		if math.Abs(actor.Vel.X) < 0.2 {
			if actor.dropping {
				g.DrawImage(screen, gfx.Image(PlayerAnimation_crouching, 1), start, actor.lastLeft)
			} else {
				g.DrawImage(screen, gfx.Image(PlayerAnimation_idle, 1), start, actor.lastLeft)
			}
		} else {
			g.DrawImage(screen, gfx.Image(PlayerAnimation_run, math.Abs(actor.Vel.X)/playerSpeedX),
				start, actor.lastLeft)
		}
	}

}
