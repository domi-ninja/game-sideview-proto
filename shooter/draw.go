package shooter

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
)

func (g *Game) DrawFilledBox(img *ebiten.Image, box *Box, col color.RGBA, aa bool) {

	vector.DrawFilledRect(img,
		float32(box.Start().X-g.cameraPos.X), float32(box.Start().Y-g.cameraPos.Y),
		float32(box.size.X), float32(box.size.Y), col, aa)
}

func (g *Game) DrawFilledRect(img *ebiten.Image, x, y, w, h float64, col *color.RGBA, aa bool) {
	vector.DrawFilledRect(img,
		float32(x), float32(y), float32(w), float32(h),
		col, aa)
}

func (g *Game) DrawTile(img *ebiten.Image, tile *Tile, aa bool) {

	vector.DrawFilledRect(img,
		float32(tile.Start().X-g.cameraPos.X), float32(tile.Start().Y-g.cameraPos.Y),
		float32(tile.size.X), float32(tile.size.Y), tile.color, aa)
}

func (g *Game) DrawText(screen *ebiten.Image, s string, x, y float64, col *color.RGBA, font *text.GoTextFace) {
	colorScale := ebiten.ColorScale{}
	colorScale.SetR(float32(col.R) / 255)
	colorScale.SetG(float32(col.G) / 255)
	colorScale.SetB(float32(col.B) / 255)

	op := &text.DrawOptions{
		DrawImageOptions: ebiten.DrawImageOptions{
			ColorScale: colorScale,
		},
		LayoutOptions: text.LayoutOptions{},
	}
	op.GeoM.Translate(x-g.cameraPos.X, y-g.cameraPos.Y)
	text.Draw(screen, s, font, op)
}

func (g *Game) DrawStrokeBox(img *ebiten.Image, box *Box, sw float64, col *color.RGBA, aa bool) {
	vector.StrokeRect(img, float32(box.Start().X-g.cameraPos.X), float32(box.Start().Y-g.cameraPos.Y), float32(box.size.X), float32(box.size.Y), float32(sw), col, aa)
}

func (g *Game) DrawStrokeRect(img *ebiten.Image, x, y, w, h, sw float64, col *color.RGBA, aa bool) {
	vector.StrokeRect(img, float32(x-g.cameraPos.X), float32(y-g.cameraPos.Y), float32(w), float32(h), float32(sw), col, aa)
}

func DrawLine(g *Game, screen *ebiten.Image, x, y, x2, y2, sw float64, col *color.RGBA, aa bool) {
	vector.StrokeLine(screen, float32(x-g.cameraPos.X), float32(y-g.cameraPos.Y), float32(x2-g.cameraPos.X), float32(y2-g.cameraPos.Y), float32(sw), col, aa)
}

func DrawCircle(g *Game, screen *ebiten.Image, x, y, r float64, col *color.RGBA, aa bool) {
	vector.DrawFilledCircle(screen, float32(x-g.cameraPos.X), float32(y-g.cameraPos.Y), float32(r), col, aa)
}

func (g *Game) DrawBullets(screen *ebiten.Image) {
	// Draw bullets
	for _, e := range g.bulletsHolder.entities {
		if e.data == nil {
			continue
		}
		bullet := e.data
		DrawLine(g, screen, bullet.prevX, bullet.prevY, bullet.pos.X, bullet.pos.Y, 1., &colorBullet, false)
		if !bullet.destroyed {
			DrawCircle(g, screen, bullet.pos.X, bullet.pos.Y, 3, &colorBullet, false)
		} else {
			DrawCircle(g, screen, bullet.pos.X, bullet.pos.Y, bullet.gunType.explosiveRange, &colorBullet, false)
		}
	}
}

func (g *Game) DrawEnemies(screen *ebiten.Image) {
	//// Draw bullets
	//for _, e := range g.enemiesHolder.entities {
	//	if e.data == nil {
	//		continue
	//	}
	//	e.data.box.Draw(g, screen)
	//}
}
