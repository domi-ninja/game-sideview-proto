package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
)

type Bullet struct {
	destroyed    bool
	life         int
	pos          *vector2.Vector2
	prevX, prevY float64
	angle        float64
	speed        float64
	gunType      *GunType
	faction      int
}

const deathAnimationLength = 10

func (g *Game) SpawnBullet(x, y, angle float64, faction int, gunType *GunType) {
	b := &Bullet{
		destroyed: false,
		pos:       &vector2.Vector2{x, y},
		angle:     angle,
		life:      gunType.bulletLife,
		speed:     gunType.bulletSpeed,
		gunType:   gunType,
		faction:   faction,
	}
	g.bulletsHolder.AddEntity(*b)
}

//func CheckCollision(pos vector2.Vector2, faction int, g *Game) (bool, interface{}) {
//	for _, box := range g.level.tiles {
//		if math.Abs(box.pos.X-pos.X) > box.size.X*2. || math.Abs(box.pos.Y-pos.Y) > box.size.Y*2. {
//			continue
//		}
//		if box.tt.HasFlag(TTF_Stairs) {
//			continue
//		}
//		if box.IsAround(pos) {
//			return true, box
//		}
//	}
//
//	for _, enemy := range g.enemiesHolder.entities {
//		if enemy.data == nil {
//			continue
//		}
//
//		if enemy.data.faction != faction && enemy.data.box.IsAround(pos) {
//			return true, enemy
//		}
//	}
//
//	return false, nil
//}

func (g *Game) UpdateBullets() {
	//// Update bullets
	//for i, e := range g.bulletsHolder.entities {
	//	if e.data == nil {
	//		continue
	//	}
	//	bullet := e.data
	//
	//	if bullet.destroyed && bullet.life <= 0 {
	//		g.bulletsHolder.entities[i].Void()
	//	}
	//
	//	bullet.prevX = bullet.pos.X
	//	bullet.prevY = bullet.pos.Y
	//
	//	dx := math.Cos(bullet.angle) * bullet.speed
	//	dy := math.Sin(bullet.angle) * bullet.speed
	//
	//	steps := 1. //math.Ceil(bullet.speed / BoxSize)
	//	var step float64
	//	for step = 0; step < steps; step++ {
	//		//f := step / steps
	//		//x := bullet.pos.X + dx*f
	//		//y := bullet.pos.Y + dy*f
	//		//
	//		//collided, with := CheckCollision(vector2.Vector2{x, y}, bullet.faction, g)
	//		//if collided {
	//		//	switch v := with.(type) {
	//		//	case *Box:
	//		//		v.health -= bullet.gunType.damage
	//		//	case *EntityEntry[Player]:
	//		//		v.data.box.health -= bullet.gunType.damage
	//		//	default:
	//		//
	//		//		log.Fatalf("%T\n", with)
	//		//		Assert(false)
	//		//	}
	//		//	bullet.destroyed = true
	//		//	bullet.life = 0 //deathAnimationLength
	//		//	break
	//		//}
	//	}
	//
	//	if !bullet.destroyed {
	//		bullet.pos.X += dx
	//		bullet.pos.Y += dy
	//	} else {
	//		bullet.pos.X += dx * (step - 1) / steps
	//		bullet.pos.Y += dy * (step - 1) / steps
	//	}
	//
	//	bullet.life--
	//	if bullet.life <= 0 {
	//		bullet.destroyed = true
	//	}
	//}
}

func (g *Game) DrawBullets(screen *ebiten.Image) {
	// Draw bullets
	for _, e := range g.bulletsHolder.entities {
		if e.data == nil {
			continue
		}
		bullet := e.data
		g.DrawLine(screen, bullet.prevX, bullet.prevY, bullet.pos.X, bullet.pos.Y, 1., &colorBullet, false)
		if !bullet.destroyed {
			DrawCircle(g, screen, bullet.pos.X, bullet.pos.Y, 3, &colorBullet, false)
		} else {
			DrawCircle(g, screen, bullet.pos.X, bullet.pos.Y, bullet.gunType.explosiveRange, &colorBullet, false)
		}
	}
}
