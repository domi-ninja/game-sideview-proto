package shooter

import (
	"context"
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/qmuntal/stateless"
	"image/color"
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
}

func NewEnemy(pos vector2.Vector2) *Player {
	p := &Player{
		box: NewBox(
			pos,
			vector2.Vector2{playerSizeX, playerSizeY},
			colorPlayer,
			TT{
				health: 1,
			},
		),
		vel: &vector2.Vector2{0, 0},
		gun: GunTypes[0],
	}
	return p
}

func NewPlayer() *Player {
	p := &Player{
		box: NewBox(
			vector2.Vector2{
				ScreenWidth / 4,
				100,
			},
			vector2.Vector2{playerSizeX, playerSizeY},
			colorPlayer,
			TT{
				health: 1,
			},
		),
		vel:     &vector2.Vector2{0, 0},
		gun:     GunTypes[0],
		faction: 1,
	}

	Assert(p.box.pos.X != 0)

	p.stateMachine = p.NewPlayerStateMachine()

	return p
}

func (p *Player) UpdatePlayer(g *Game) {

	p.MoveAndSlide(g)
}

func (p *Player) MoveAndSlide(g *Game) {
	var movedBox = p.box.Clone()

	movedBox.pos = movedBox.pos.Add(p.vel)

	g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, movedBox)
	//for d := 0.; d < p.vel.Magnitude(); d++ {
	//	collX, collY := p.GetBoxCollisions(g)
	//}
}

func (p *Player) GetBoxCollisions(g *Game) {
	inLevel, gridX, gridY := g.level.PosFromCoords(p.box.pos.X, p.box.pos.Y)
	if !inLevel {
		return
	}
	for x1 := -1; x1 < 1; x1++ {
		for y1 := -1; y1 <= 1; y1++ {
			box := g.level.GetBoxSafe(gridX+x1, gridY+y1)
			if box != nil {
				clone := box.Clone()
				clone.color = &color.RGBA{
					150, 150, 150, 255,
				}
				g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, clone)
			}
		}
	}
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

func (p *Player) HandleInputDirect(g *Game) {

	state := p.State()

	// Jump when space is pressed and player is grounded
	if ebiten.IsKeyPressed(ebiten.KeySpace) && state.grounded {
		p.stateMachine.Fire(ptNoground)
		if !ebiten.IsKeyPressed(ebiten.KeyS) {
			p.vel.Y = jumpForce
		}
	}

	if ebiten.IsKeyPressed(ebiten.Key1) {
		p.gun = GunTypes[0]
	}
	if ebiten.IsKeyPressed(ebiten.Key2) {
		p.gun = GunTypes[1]
	}
	if ebiten.IsKeyPressed(ebiten.Key3) {
		p.gun = GunTypes[2]
	}
	if ebiten.IsKeyPressed(ebiten.Key4) {
		p.gun = GunTypes[3]
	}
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
		angle := p.Angle(g, &g.mouse)
		p.SpawnBullet(g, angle)
		p.shotCool = p.gun.cooldown
	}
	if p.shotCool > 0 {
		p.shotCool--
	}
}

func (p *Player) Draw(g *Game, screen *ebiten.Image) {

	angle := p.Angle(g, &g.mouse)

	p.box.Draw(g, screen)

	Assert(!math.IsNaN(p.box.pos.X))
	if p.box.pos.X > ScreenWidth || p.box.pos.Y > ScreenHeight || p.box.pos.X < 0 || p.box.pos.Y < 0 {
		DrawLine(g, screen, ScreenWidth/2, ScreenHeight/2, p.box.pos.X, p.box.pos.Y, 2., rgba(0xff00ff), true)
	}
	// Draw aim line
	DrawLine(g, screen, p.box.pos.X, p.box.pos.Y,
		g.player.box.pos.X+math.Cos(angle)*3000,
		g.player.box.pos.Y+math.Sin(angle)*3000, 2., &colorLine, true)

}

func (p *Player) Angle(g *Game, toScreenPos *vector2.Vector2) float64 {

	// Calculate player angle based on toScreenPos position
	dx := float64(toScreenPos.X+g.cameraPos.X) - p.box.pos.X
	dy := float64(toScreenPos.Y+g.cameraPos.Y) - p.box.pos.Y
	return math.Atan2(dy, dx)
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
