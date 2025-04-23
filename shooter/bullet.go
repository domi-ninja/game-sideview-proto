package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"math"
)

type Bullet struct {
	destroyed    bool
	life         int
	x, y         float64
	prevX, prevY float64
	angle        float64
	speed        float64
	gunType      *GunType
}

const deathAnimationLength = 10

func (g *Game) SpawnBullet(x, y, angle float64, gunType GunType) {
	b := &Bullet{
		destroyed: false,
		x:         x,
		y:         y,
		angle:     angle,
		life:      gunType.bulletLife,
		speed:     gunType.bulletSpeed,
		gunType:   &gunType,
	}
	g.bulletsHolder.AddEntity(b)
}

func CheckCollision(vec vector2.Vector2, g *Game) (bool, interface{}) {
	for _, box := range g.level.boxes {
		if box.IsAround(vector2.Vector2{vec.X, vec.Y}) {
			if box.tt.HasFlag(TTF_Stairs) {
				continue
			}
			return true, box
		}
	}

	return false, nil
}

func (g *Game) UpdateBullets() {
	// Update bullets
	for i, e := range g.bulletsHolder.entities {
		if e.data == nil {
			continue
		}
		bullet := e.data

		if bullet.destroyed && bullet.life <= 0 {
			g.bulletsHolder.entities[i].Void()
		}

		bullet.prevX = bullet.x
		bullet.prevY = bullet.y

		dx := math.Cos(bullet.angle) * bullet.speed
		dy := math.Sin(bullet.angle) * bullet.speed

		steps := math.Ceil(bullet.speed / BoxSize)
		var step float64
		for step = 0; step < steps; step++ {
			f := step / steps
			x := bullet.x + dx*f
			y := bullet.y + dy*f

			collided, with := CheckCollision(vector2.Vector2{x, y}, g)
			if collided {
				switch v := with.(type) {
				case *Box:
					v.health -= bullet.gunType.damage
					// here v has type T
				default:
					Assert(false)
				}
				bullet.destroyed = true
				bullet.life = 0 //deathAnimationLength
				break
			}
		}

		if !bullet.destroyed {
			bullet.x += dx
			bullet.y += dy
		} else {
			bullet.x += dx * (step - 1) / steps
			bullet.y += dy * (step - 1) / steps
		}

		bullet.life--
		if bullet.life <= 0 {
			bullet.destroyed = true
		}
	}
}
