package shooter

import (
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
)

func (g *Game) DrawImage(screen *ebiten.Image, img *ebiten.Image, pos vector2.Vector2, flipped bool) {
	opts := &ebiten.DrawImageOptions{}
	//-float64(img.Bounds().Size()).X*0.5
	if flipped {
		opts.GeoM.Scale(-1, 1)
		opts.GeoM.Translate(float64(img.Bounds().Size().X), 0)
	} else {
		opts.GeoM.Scale(1, 1)
	}
	opts.GeoM.Translate(pos.X, pos.Y)
	opts.GeoM.Translate(-g.cameraPos.X, -g.cameraPos.Y)
	screen.DrawImage(img, opts)
}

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

func (g *Game) DrawStrokeBox(img *ebiten.Image, box *Box, strokeWidth float64, col *color.RGBA, aa bool) {
	vector.StrokeRect(img, float32(box.Start().X-g.cameraPos.X),
		float32(box.Start().Y-g.cameraPos.Y), float32(box.size.X)-1, float32(box.size.Y)-1, float32(strokeWidth), col, aa)
}

func (g *Game) DrawStrokeRect(img *ebiten.Image, x, y, w, h, strokeWidth float64, col *color.RGBA, aa bool) {
	vector.StrokeRect(img, float32(x-g.cameraPos.X), float32(y-g.cameraPos.Y), float32(w), float32(h), float32(strokeWidth), col, aa)
}

func (g *Game) DrawLine(screen *ebiten.Image,
	x float64, y float64, x2 float64, y2 float64, strokeWidth float64, col *color.RGBA, aa bool) {
	vector.StrokeLine(screen, float32(x-g.cameraPos.X), float32(y-g.cameraPos.Y),
		float32(x2-g.cameraPos.X), float32(y2-g.cameraPos.Y), float32(strokeWidth), col, aa)
}

func DrawCircle(g *Game, screen *ebiten.Image, x, y, r float64, col *color.RGBA, aa bool) {
	vector.DrawFilledCircle(screen, float32(x-g.cameraPos.X), float32(y-g.cameraPos.Y), float32(r), col, aa)
}
