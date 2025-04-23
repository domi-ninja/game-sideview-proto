package shooter

import (
	"context"
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qmuntal/stateless"
	"image/color"
	"log"
	"math"
)

type Player struct {
	shotCool int
	grounded bool

	onInput      func()
	stateMachine *stateless.StateMachine
	vel          *vector2.Vector2
	box          *Box
	gun          GunType
	faction      int
	color        *color.RGBA
	aim          *vector2.Vector2
	debugVelX    float64
	debugVelY    float64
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

func NewPlayer() *Player {
	p := &Player{
		box: NewBox(
			vector2.Vector2{
				ScreenWidth / 4,
				460,
			},
			vector2.Vector2{playerSizeX, playerSizeY},
		),
		color:   &colorPlayer,
		vel:     &vector2.Vector2{0, 0},
		gun:     GunTypes[0],
		faction: 1,
		aim:     &vector2.Vector2{0, 0},
	}

	Assert(p.box.pos.X != 0)

	p.stateMachine = p.NewPlayerStateMachine()

	return p
}

func (p *Player) UpdatePlayer(g *Game) {

	g.HandleInputDirect(p)

	p.box.pos = p.box.pos.Add(p.vel)

	againstBoxes := p.GetBoxCollisions(g, &vector2.Vector2{p.debugVelX, p.debugVelY})
	g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, againstBoxes...)

	debugHit := g.level.CollisionVectorToTile(p.box.pos, p.aim)
	if debugHit != nil {
		g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, debugHit.Box)
	}

	p.vel = p.vel.MulScalar(0.9)
	test, test2 := p.MoveAndSlideTest(g, againstBoxes)
	g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, test, test2)
}

func (p *Player) MoveAndSlideTest(g *Game, againstBoxes []*Box) (*Box, *Box) {
	var movedBox = p.box.Clone()
	var collidedBox = p.box.Clone()

	movedBox.pos = movedBox.pos.Add(p.vel).Add(&vector2.Vector2{p.debugVelX, p.debugVelY})

	g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, movedBox)

	signX, signY := 1, 1
	minY := float64(g.level.height * BoxSize)
	if signX > 0 && signY > 0 {
		for _, b := range againstBoxes {
			if b.Start().X > movedBox.End().X || b.End().X < movedBox.Start().X {
				continue
			}

			if b.Start().Y < minY {
				minY = b.Start().Y
				g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, b)
			}
		}
	}

	log.Print(movedBox.pos.Y, ",", collidedBox.pos.Y, ",", minY)
	collidedBox.pos = collidedBox.pos.Add(&vector2.Vector2{0, minY - p.box.End().Y})
	return movedBox, collidedBox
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
				clone := tile.Box.Clone()
				result = append(result, clone)
			}
		}
	}
	return result
}

//func (p *Player) UpdatePlayer(g *Game) {
//
//	p.box.debugBoxesCollisions = make([]*Box, 0)
//	p.box.debugLines = make([]Line, 0)
//
//	Assert(p.box.pos.X != 0)
//	Assert(p.vel.X != math.NaN())
//
//	pState := p.State()
//
//	if pState.grounded {
//
//	} else {
//		// Apply gravity and vertical movement
//		p.vel.Y += gravity
//	}
//
//	var movedBox = p.box.Clone()
//
//	//resCurrent := g.GetPlayerCollisions(p.box)
//	//stuck := len(resCurrent) > 0
//	//g.AssertStop(!stuck)
//
//	f := 1.
//
//	movedBox.pos = p.box.pos.Add(&vector2.Vector2{
//		p.vel.X * f,
//		p.vel.Y * f,
//	})
//	movedBox.color = rgba(0xffff00)
//
//	p.box.debugBoxesCollisions = append(p.box.debugBoxesCollisions, movedBox)
//
//	for ci, c := range p.box.Corners() {
//		line := Line{
//			start: movedBox.Corners()[ci],
//			end:   c,
//			col:   *rgba(0xff0066),
//		}
//		p.box.debugLines = append(p.box.debugLines, line)
//
//		//line.start.Sub(&line.end).Dot()
//	}
//
//	allCollidedBoxes := g.GetPlayerCollisions(movedBox)
//	collidedBoxes := make([]*Box, 0)
//	for _, cb := range allCollidedBoxes {
//		if cb.tt.HasFlag(TTF_Stairs) {
//			if p.vel.Y < 0 {
//				continue
//			}
//			if ebiten.IsKeyPressed(ebiten.KeyS) {
//				continue
//			}
//		}
//
//		collidedBoxes = append(collidedBoxes, cb)
//	}
//	if len(collidedBoxes) > 0 {
//		delta := p.box.BoxCollisionShortestDistance(collidedBoxes)
//		p.box.pos = p.box.pos.Add((&delta).MulScalar(0.95))
//		p.vel = &vector2.Vector2{0, 0}
//
//	} else {
//		p.box.pos = movedBox.pos
//		legBox := p.box.Clone()
//		legBox.pos.Y += 2 + p.vel.Y
//		legColl := g.GetPlayerCollisions(legBox)
//		if len(legColl) == 0 {
//			p.stateMachine.Fire(ptNoground)
//		} else {
//			p.stateMachine.Fire(ptGround)
//		}
//	}
//
//	p.HandleInputDirect(g)
//}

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
