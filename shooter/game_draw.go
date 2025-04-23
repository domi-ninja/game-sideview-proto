package shooter

import (
	"fmt"
	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"math"
)

func (g *Game) Draw(screen *ebiten.Image) {
	//g.cameraPos = &vector2.Vector2{g.player.box.pos.X - ScreenWidth/2, g.player.box.pos.Y - ScreenHeight/2}

	screen.Fill(bgColor)

	g.DrawLevel(screen)

	g.DrawPlayers(screen)

	//g.player.Draw(g, screen)

	g.DrawBullets(screen)

	g.DrawDebug(screen)

}

func (g *Game) DrawDebug(screen *ebiten.Image) {
	//col := &color.RGBA{255, 0, 129, 255}
	for _, debug := range g.actorCollisionDebugBoxes {
		g.DrawStrokeBox(screen, debug.Box, 1., debug.color, false)
	}

	for _, debug := range g.debugLines {
		g.DrawLine(screen, debug.start.X, debug.start.Y, debug.end.X, debug.end.Y, 1, debug.col, false)
	}

	g.actorCollisionDebugBoxes = make([]*DebugCollBox, 0)
	g.debugLines = make([]*debugLine, 0)

	if g.debugText {
		ebitenutil.DebugPrint(screen, fmt.Sprint("cam=", g.cameraPos, " fps=", math.Floor(ebiten.ActualFPS()),
			" player:", g.player.Actor().pos, ",", g.player.DebugStateStr(), " grounded=", g.player.Actor().grounded,
			"\ntime1_bulletHolder_clean:", g.debugTimes.time1_bulletHolder_clean,
			"\ntime2_UpdatePlayer:", g.debugTimes.time2_UpdatePlayer,
			"\ntime3_UpdateBullets:", g.debugTimes.time3_UpdateBullets,
			"\ntime4_UpdateBoxes:", g.debugTimes.time4_UpdateBoxes,
			"\ntime5_UpdateEnemies:", g.debugTimes.time5_UpdateEnemies,
			"\ngun: ", fmt.Sprintf("%+v", g.player.Gun()),
			"\nlevel.tilesDestoyedCount:", fmt.Sprint(g.level.tilesDestoyedCount),
		))
	}
}

func (g *Game) DrawLevel(screen *ebiten.Image) {

	//screen.DrawImage()
	
	g.DrawStrokeRect(screen, levelDrawPadding, levelDrawPadding, ScreenWidth-levelDrawPadding*2,
		ScreenHeight-levelDrawPadding*2, 2., rgba(0x666666), false)
	vector.StrokeRect(screen, levelDrawPadding, levelDrawPadding, ScreenWidth-levelDrawPadding*2,
		ScreenHeight-levelDrawPadding*2, 1, rgba(0xffaa00), false)

	bx1 := g.cameraPos.X + levelDrawPadding
	by1 := g.cameraPos.Y + levelDrawPadding
	bx2 := g.cameraPos.X + ScreenWidth - levelDrawPadding
	by2 := g.cameraPos.Y + ScreenHeight - levelDrawPadding

	var first *Tile = nil
	var firstX, firstY int
	// Draw tiles
	for x := 0; x < g.level.width; x++ {
		for y := 0; y < g.level.height; y++ {
			tile := g.level.tiles[x][y]

			if tile == nil {
				continue
			}

			if tile.pos.X < bx1 ||
				tile.pos.Y < by1 ||
				tile.pos.X > bx2 ||
				tile.pos.Y > by2 {
				continue
			}

			if first == nil {
				first = tile
				firstX = x
				firstY = y
			}
			g.DrawTile(screen, tile, false)

		}
	}

	opts := &ebiten.DrawImageOptions{}
	opts.GeoM.Scale(2, 2)
	opts.GeoM.Translate(-g.cameraPos.X, -g.cameraPos.Y)
	screen.DrawImage(g.level.imageForeground, opts)
	if first != nil {
		text := fmt.Sprint("gx:", firstX, " gy:", firstY, " x:", first.pos.X, " y:", first.pos.Y)
		g.DrawText(screen, text, first.pos.X, first.pos.Y, rgba(0xaa7733), g.font)
	}

	for x := 0; x < g.level.width; x++ {
		for y := 0; y < g.level.height; y++ {
			if !g.level.touched[x][y] {
				continue
			}
			tile := g.level.GetTileSafe(x, y)
			if tile == nil {
				box := &Box{
					pos: &vector2.Vector2{
						float64(x)*BoxSize + BoxSize/2,
						float64(y)*BoxSize + BoxSize/2,
					},
					size: &vector2.Vector2{
						BoxSize, BoxSize,
					},
				}
				if box.pos.X < bx1 ||
					box.pos.Y < by1 ||
					box.pos.X > bx2 ||
					box.pos.Y > by2 {
					continue
				}

				g.DrawFilledBox(screen, box, *rgba(0x440000), false)
			} else {
				g.DrawTile(screen, tile, false)
			}
		}
	}
}

//func (g *Game) CamBounds() *Box {
//	return NewBox(
//		*g.cameraPos.Add(&vector2.Vector2{
//			float64(ScreenWidth) + levelDrawPadding,
//			float64(ScreenHeight) + levelDrawPadding,
//		}),
//		vector2.Vector2{
//			float64(ScreenWidth) - levelDrawPadding*2,
//			float64(ScreenHeight) - levelDrawPadding*2,
//		},
//	)
//}

func (g *Game) DrawPlayers(screen *ebiten.Image) {
	// Draw bullets
	for _, e := range g.playerHolder.entities {
		if e.data == nil {
			continue
		}
		var player PlayerI = (*e.data).(PlayerI)
		player.Draw(g, screen)
	}
}
