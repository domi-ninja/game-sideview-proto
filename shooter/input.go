package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *Game) HandleInputDirect(p *Player) {

	//state := p.State()

	//// Jump when space is pressed and player is grounded
	//if ebiten.IsKeyPressed(ebiten.KeySpace) && state.grounded {
	//	p.stateMachine.Fire(ptNoground)
	//	if !ebiten.IsKeyPressed(ebiten.KeyS) {
	//		p.vel.Y = playerJumpVelocityY
	//	}
	//}

	Assert(g.player.Actor().pos.X != 0)

	dx, dy := p.ScreencordsVector(g, &g.mouse)
	//angle := math.Atan2(dy, dx)
	p.aim = &vector2.Vector2{
		dx,
		dy,
		//p.box.pos.X + math.Cos(angle)*3000,
		//p.box.pos.Y + math.Sin(angle)*3000,
	}

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		p.actor.Vel.X = dx
		p.actor.Vel.Y = dy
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

		if inpututil.IsKeyJustPressed(ebiten.KeySpace) && g.player.Actor().grounded {
			p.actor.Vel = &vector2.Vector2{p.actor.Vel.X, playerJumpVelocityY}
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
	//if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && p.shotCool <= 0 {
	//	angle := p.Angle(g, &g.mouse)
	//	p.SpawnBullet(g, angle)
	//	p.shotCool = p.gun.cooldown
	//}
	//if p.shotCool > 0 {
	//	p.shotCool--
	//}
}
