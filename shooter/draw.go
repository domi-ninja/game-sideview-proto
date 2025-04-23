package shooter

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
)

func (box *Box) Draw(screen *ebiten.Image) {

	if box.debugColl {
		ebitenutil.DrawRect(screen, box.Start().X, box.Start().Y, box.size.X, box.size.Y,
			color.RGBA{0xff, 0, 0, 0xff})
	} else {
		if box.health > 0 {
			hpPercent := float64(box.health)/float64(box.tt.health)*0.5 + 0.5
			ebitenutil.DrawRect(screen, box.Start().X, box.Start().Y, box.size.X*hpPercent, box.size.Y*hpPercent, box.color)
		}
	}

	for _, d := range box.debugBoxesCollisions {
		vector.StrokeRect(screen, float32(d.Start().X), float32(d.Start().Y), float32(d.size.X), float32(d.size.Y),
			1, d.color, true)
	}

	for _, d := range box.debugLines {
		vector.StrokeLine(screen, float32(d.start.X), float32(d.start.Y), float32(d.end.X), float32(d.end.Y),
			1, d.col, true)
	}
}

func (g *Game) DrawBullets(screen *ebiten.Image) {
	// Draw bullets
	for _, e := range g.bulletsHolder.entities {
		if e.data == nil {
			continue
		}
		bullet := e.data
		ebitenutil.DrawLine(screen, bullet.prevX, bullet.prevY, bullet.pos.X, bullet.pos.Y, colorBullet)
		if !bullet.destroyed {
			ebitenutil.DrawCircle(screen, bullet.pos.X, bullet.pos.Y, 3, colorBullet)
		} else {
			ebitenutil.DrawCircle(screen, bullet.pos.X, bullet.pos.Y, bullet.gunType.explosiveRange, colorBullet)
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
