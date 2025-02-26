package shooter

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

func (g *Game) DrawBullets(screen *ebiten.Image) {
	// Draw bullets
	for _, e := range g.bulletsHolder.entities {
		if e.data == nil {
			continue
		}
		bullet := e.data
		ebitenutil.DrawLine(screen, bullet.prevX, bullet.prevY, bullet.x, bullet.y, colorBullet)
		if !bullet.destroyed {
			ebitenutil.DrawCircle(screen, bullet.x, bullet.y, 3, colorBullet)
		} else {
			ebitenutil.DrawCircle(screen, bullet.x, bullet.y, bullet.gunType.explosiveRange, colorBullet)
		}
	}
}

func (g *Game) DrawEnemies(screen *ebiten.Image) {
	// Draw bullets
	for _, e := range g.enemiesHolder.entities {
		if e.data == nil {
			continue
		}
		e.data.box.Draw(screen)
	}
}
