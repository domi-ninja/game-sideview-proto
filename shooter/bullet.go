package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"math"
)

type Bullet struct {
	destroyed   bool
	punchPoints int
	lifeTime    int
	pos         *vector2.Vector2
	prevPos     *vector2.Vector2
	angle       float64
	speed       *vector2.Vector2
	gunType     *GunType
	faction     int
}

const deathAnimationLength = 10

func (g *Game) SpawnBullet(pos vector2.Vector2, angle float64, faction int, gunType *GunType) {
	b := &Bullet{
		destroyed:   false,
		pos:         &pos,
		prevPos:     &pos,
		lifeTime:    gunType.bulletLife,
		punchPoints: gunType.punchPoints,
		speed: &vector2.Vector2{
			gunType.bulletSpeed * math.Sin(angle),
			-gunType.bulletSpeed * math.Cos(angle),
		},
		gunType: gunType,
		faction: faction,
	}
	g.bulletsHolder.AddEntity(b)
}

func (g *Game) UpdateBullets() {
	// Update bullets
	for _, e := range g.bulletsHolder.entities {
		if e.data == nil {
			continue
		}
		bullet := e.data

		if bullet.destroyed {
			bullet.prevPos.X = bullet.pos.X
			bullet.prevPos.Y = bullet.pos.Y
			if bullet.lifeTime > 0 {
				bullet.lifeTime -= 1
			} else {
				e.Void()
			}

			continue
		}

		for {
			tileHit := g.level.CollisionVectorToTile(bullet.pos, bullet.speed)
			if tileHit != nil {
				_, gx, gy := g.level.PosFromCoords(tileHit.pos.X, tileHit.pos.Y)
				g.level.touched[gx][gy] = true
				tileHit.health -= bullet.gunType.tileDamage
				if tileHit.health <= 0 {
					g.level.tiles[gx][gy] = nil
					tileHit.health = 0
				}
				bullet.punchPoints -= tileHit.health
				if bullet.punchPoints <= 0 {
					bullet.destroyed = true
					f := (tileHit.pos.X - bullet.pos.X) / bullet.speed.X
					bullet.pos = bullet.pos.Add(bullet.speed.MulScalar(f))
					bullet.lifeTime = deathAnimationLength
					g.level.explode(g, gx, gy, bullet.gunType)
					break
				}
			} else {
				break
			}
			if bullet.punchPoints <= 0 {
				break
			}
		}
		if bullet.destroyed {
			continue
		}

		bullet.prevPos.X = bullet.pos.X
		bullet.prevPos.Y = bullet.pos.Y
		bullet.pos = bullet.pos.Add(bullet.speed)
		bullet.speed = bullet.speed.Add(&vector2.Vector2{0, gravity})

		bullet.lifeTime--
		if bullet.lifeTime <= 0 {
			bullet.destroyed = true
		}
	}
}

func (g *Game) DrawBullets(screen *ebiten.Image) {
	// Draw bullets
	for _, e := range g.bulletsHolder.entities {
		if e.data == nil {
			continue
		}
		bullet := e.data
		g.DrawLine(screen, bullet.prevPos.X, bullet.prevPos.Y, bullet.pos.X, bullet.pos.Y, 1., &colorBullet, false)
		if !bullet.destroyed {
			DrawCircle(g, screen, bullet.pos.X, bullet.pos.Y, bullet.gunType.bulletSize, &colorBullet, false)
		} else {
			DrawCircle(g, screen, bullet.pos.X, bullet.pos.Y, bullet.gunType.explosiveRange, &colorBullet, false)
		}
	}
}
