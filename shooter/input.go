package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *Game) HandleInputDirect(p *Player) {

	//state := p.State()

	//// TryJump when space is pressed and player is grounded
	//if ebiten.IsKeyPressed(ebiten.KeySpace) && state.grounded {
	//	p.stateMachine.Fire(ptNoground)
	//	if !ebiten.IsKeyPressed(ebiten.KeyS) {
	//		p.vel.Y = playerJumpVelocityY
	//	}
	//}

	Assert(g.player.Actor().pos.X != 0)

	dx, dy := p.ScreencordsVector(g, &g.mouse)
	p.aim = &vector2.Vector2{
		dx,
		dy,
	}

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		for _, a := range g.playerHolder.entities {
			if a.data != nil {
				var npc PlayerI = *a.data
				var pather *Pather = npc.Pather()
				if pather != nil {

					// TODO check
					pather.setTarget(*npc.Actor().pos, *g.cameraPos.Add(&g.mouse))
				}
			}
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

	if ebiten.IsKeyPressed(ebiten.KeyShift) {
		// Horizontal movement
		if ebiten.IsKeyPressed(ebiten.KeyA) {
			g.cameraPos.X -= cameraSpeed
		}
		if ebiten.IsKeyPressed(ebiten.KeyD) {
			g.cameraPos.X += cameraSpeed
		}

		if ebiten.IsKeyPressed(ebiten.KeyW) {
			g.cameraPos.Y -= cameraSpeed
		}
		if ebiten.IsKeyPressed(ebiten.KeyS) {
			g.cameraPos.Y += cameraSpeed
		}

	} else {

		horzMove := false
		// Horizontal movement
		if ebiten.IsKeyPressed(ebiten.KeyA) {
			p.actor.Vel.X = -playerSpeedX
			horzMove = true
		}
		if ebiten.IsKeyPressed(ebiten.KeyD) {
			p.actor.Vel.X = playerSpeedX
			horzMove = true
		}
		if ebiten.IsKeyPressed(ebiten.KeyS) {
			p.actor.dropping = true
		} else {
			p.actor.dropping = false
		}

		if !horzMove {
			p.actor.Vel.X *= playerSpeedXSlowdown
		}

		if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			p.actor.TryJump()
		}
		//if ebiten.IsKeyPressed(ebiten.KeyW) {
		//	p.box.pos.Y -= playerSpeedX * 5
		//}
		//if ebiten.IsKeyPressed(ebiten.KeyS) {
		//	p.box.pos.Y += playerSpeedX * 5
		//}
	}

	//p.vel.X *= playerFrictionX

	//// Update shooting with delay
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {

		p.Shoot(g)
	}
	//if p.shotCool > 0 {
	//	p.shotCool--
	//}
}
