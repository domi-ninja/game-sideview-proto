package shooter

import (
	"fmt"
	"image/color"
	"image/png"
	"log"
	"math"
	"math/rand/v2"
	"os"

	"github.com/deeean/go-vector/vector2"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Level struct {
	width, height int
	data          [][]*TT
	tiles         [][]*Tile
	spawns        map[int][]*vector2.Vector2
	fg            *ebiten.Image
	touched       [][]bool

	tilesDestoyedCount int
}

func NewLevel(width, height int) *Level {
	l := &Level{
		width:   width,
		height:  height,
		data:    make([][]*TT, width*height),
		tiles:   make([][]*Tile, width*height),
		spawns:  make(map[int][]*vector2.Vector2),
		touched: make([][]bool, width*height),
	}

	for x := 0; x < width; x++ {
		l.data[x] = make([]*TT, height)
		l.tiles[x] = make([]*Tile, height)
		l.touched[x] = make([]bool, height)
	}

	return l
}

// why
func colorColorTocolorRGBA(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()

	return color.RGBA{
		R: uint8(r),
		G: uint8(g),
		B: uint8(b),
		A: uint8(a),
	}
}

const (
	SPAWN_DEFENDER = iota
	SPAWN_ASSAULT
)

func LevelFromImage(levelName string, game *Game) *Level {
	filename := "./levels/" + levelName + ".png"
	bytes, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	png, err2 := png.Decode(bytes)
	if err2 != nil {
		log.Fatal(err)
	}

	width := png.Bounds().Size().X
	height := png.Bounds().Size().Y
	level := NewLevel(width, height)

	// load data from image
	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			c := colorColorTocolorRGBA(png.At(x, y))

			tt, exists := TileTypes()[c]
			if !exists {
				log.Fatal("TT not found by color=", rgbStr(c))
			}

			level.data[x][y] = &tt

		}
	}

	level.generateTiles()
	level.loadSpawns()

	filenameFg := "./levels/" + levelName + "-fg.png"
	level.fg, _, err = ebitenutil.NewImageFromFile(filenameFg)
	if err != nil {
		log.Fatal(err)
	}
	return level
}

func rgbStr(c color.RGBA) string {
	return fmt.Sprintf("%x", c)
}

func (l *Level) CollisionVectorToTile(position *vector2.Vector2, vector *vector2.Vector2) *Tile {
	vectorLength := vector.Magnitude()
	vectorNorm := vector.Normalize()
	vectorStep := vectorNorm.MulScalar(BoxSize * 0.5)
	v := &vector2.Vector2{}
	for v.Magnitude() < vectorLength {
		v = v.Add(vectorStep)
		ok, gridX, gridY := l.PosFromCoords(position.X+v.X, position.Y+v.Y)
		if !ok {
			continue
		}
		tile := l.GetTileSafe(gridX, gridY)
		if tile == nil || tile.tt.HasFlag(TTF_Air) || (tile.tt.HasFlag(TTF_Stairs) && vector.Y < 0) {
			continue
		}
		return tile
	}

	return nil
}

func (l *Level) PosFromCoords(x, y float64) (inLevel bool, gridX, gridY int) {
	gridX = int(x / BoxSize)
	gridY = int(y / BoxSize)
	if gridX < 0 || gridY < 0 || gridX >= l.width || gridY >= l.height {
		return false, -1, -1
	}
	return true, gridX, gridY
}

//func (l *Level) boxFromCoords(x, y float64) *Box {
//	gridX := int(x / BoxSize)
//	gridY := int(y / BoxSize)
//	pos := l.Pos(gridX, gridY)
//	if pos == -1 {
//		return nil
//	}
//	return l.tiles[pos]
//}

func (l *Level) Noise() []float64 {
	level := make([]float64, l.width*l.height)
	for i := range level {
		level[i] = rand.Float64()
	}

	return level
}

func (l *Level) loadSpawns() {
	l.spawns[SPAWN_DEFENDER] = make([]*vector2.Vector2, 0)
	l.spawns[SPAWN_ASSAULT] = make([]*vector2.Vector2, 0)
	for x := 0; x < l.width; x++ {
		for y := 0; y < l.height; y++ {
			if l.tiles[x][y] != nil {
				tt := l.data[x][y]
				tile := l.tiles[x][y]
				if tt.HasFlag(TTF_SpawnDefender) {
					l.spawns[SPAWN_DEFENDER] = append(l.spawns[SPAWN_DEFENDER], tile.pos)
				}
				if tt.HasFlag(TTF_SpawnAssaulter) {
					l.spawns[SPAWN_ASSAULT] = append(l.spawns[SPAWN_ASSAULT], tile.pos)
				}
			}
		}
	}
}

func (l *Level) generateTiles() {
	Assert(len(l.data) > 0)
	for x := 0; x < l.width; x++ {
		for y := 0; y < l.height; y++ {
			if l.data[x][y] != nil {
				tt := l.data[x][y]
				if tt.color.A == 0 {
					continue
				}
				newBox := NewTile(
					vector2.Vector2{
						(float64(x) + 0.5) * BoxSize,
						(float64(y) + 0.5) * BoxSize,
					},
					vector2.Vector2{
						X: BoxSize,
						Y: BoxSize,
					},
					tt.color,
					*tt,
				)

				l.tiles[x][y] = newBox
			}
		}
	}
}

func (l *Level) GetTileSafe(gridX, gridY int) *Tile {
	if gridX < 0 || gridX >= l.width || gridY < 0 || gridY >= l.height {
		return nil
	}
	return l.tiles[gridX][gridY]
}

const (
	NpcType_EnemyTest = iota
)

const (
	Faction_Enemy = iota
)

type NpcType struct {
	Faction int
	GunType *GunType
}

func NpcTypes() map[int]*NpcType {
	return map[int]*NpcType{
		NpcType_EnemyTest: {
			Faction: Faction_Enemy,
			GunType: GunTypes[0],
		},
	}
}

func LevelNpcs(levelName string) map[string][]int {
	return map[string][]int{
		"1": {
			NpcType_EnemyTest,
		},
	}
}

func (l *Level) spawnNpcs(levelName string, g *Game) {
	levelNpcs := LevelNpcs(levelName)[levelName]
	npcTypes := NpcTypes()
	for spawnIdx, spawnPos := range l.spawns[SPAWN_DEFENDER] {
		if spawnIdx >= len(levelNpcs) {
			log.Println("Not enough npc types defined in level '", levelName, "'")
			return
		}
		npcTypeId := levelNpcs[spawnIdx]
		npcType := npcTypes[npcTypeId]
		var npc PlayerI = NewNpc(*spawnPos, npcType)

		// randomSpawn := l.spawns[SPAWN_DEFENDER][rand.Int()%len(l.spawns[SPAWN_DEFENDER])]
		// npc.(*Npc).moveTarget = randomSpawn
		jumpHeightBlocks := int(jumpHeight(playerJumpVelocityY) / BoxSize)
		pather := NewPather(l, jumpHeightBlocks)
		npc.(*Npc).pather = pather
		//_, tx, ty := l.PosFromCoords(randomSpawn.X, randomSpawn.Y)
		//_, x, y := l.PosFromCoords(npc.(*Npc).actor.pos.X, npc.(*Npc).actor.pos.Y)
		//pather.calcPath(x, y, tx, ty)
		g.playerHolder.AddEntity(&npc)
	}
}

func (l *Level) explode(g *Game, gx int, gy int, gunType *GunType) {
	wx := int(math.Floor(gunType.explosiveRange / BoxSize))
	wy := int(math.Floor(gunType.explosiveRange / BoxSize))
	for dx := -wx; dx <= wx; dx++ {
		for dy := -wy; dy <= wy; dy++ {
			tile := g.level.GetTileSafe(gx+dx, gy+dy)
			if tile == nil {
				continue
			}
			if float64(dx*dx*BoxSize)+float64(dy*dy*BoxSize) >
				gunType.explosiveRange*gunType.explosiveRange {
				continue
			}
			l.damageTile(g, gx+dx, gy+dy, gunType)
		}
	}
}

func (l *Level) damageTile(g *Game, gx int, gy int, gunType *GunType) {
	tile := g.level.GetTileSafe(gx, gy)
	if tile == nil {
		return
	}
	tile.health -= gunType.tileDamage
	g.level.touched[gx][gy] = true
	if tile.health <= 0 {
		if tile.tt.destroyInto != "" {
			// g.level.tiles[gx][gy] =
			tt := getTileType(tile.tt.destroyInto)
			g.level.tiles[gx][gy] = NewTile(*tile.pos, *tile.size, tt.color, *tt)
			tile.tt = *getTileType(tile.tt.destroyInto)
			return
		}
		g.level.tiles[gx][gy] = nil
		l.tilesDestoyedCount++
	}
}

func (l *Level) passable(x int, y int) bool {
	if tile := l.GetTileSafe(x, y); tile == nil || (tile.tt.HasFlag(TTF_Air) || tile.tt.HasFlag(TTF_Stairs)) {
		return true
	}
	return false
}

func (l *Level) standable(x int, y int) bool {
	if tile := l.GetTileSafe(x, y); tile != nil && !(tile.tt.HasFlag(TTF_Air)) {
		return true
	}
	return false
}

func (l *Level) CoordsFromPos(gx int, gy int) *vector2.Vector2 {
	return &vector2.Vector2{float64(gx)*BoxSize + BoxSize/2, float64(gy)*BoxSize + BoxSize/2}
}

const tilesDestroyedEnemyUpdateTresh = 30

func (l *Level) Update(g *Game) {
	if l.tilesDestoyedCount > tilesDestroyedEnemyUpdateTresh {
		l.tilesDestoyedCount = 0
		var player *PlayerI
		for player = range g.playerHolder.Each() {
			var pather *Pather = (*player).Pather()
			if pather != nil {
				pather.pathIndexed = false
			}
		}
	}
}
