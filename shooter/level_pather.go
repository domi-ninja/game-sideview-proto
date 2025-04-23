package shooter

import "github.com/deeean/go-vector/vector2"

type Pather struct {
	data           [][]int
	level          *Level
	tx             int
	ty             int
	collisionBoxes []*DebugCollBox
}

func (p *Pather) HasFlag(x int, y int, flag int) bool {
	return (p.data[x][y] & flag) != 0
}

const (
	PatherFlag_Visited    = 1
	PatherFlag_Obstructed = 2
	PatherFlag_Path       = 4
)

func (p Pather) CalcPath(x, y, tx, ty int) {
	p.tx = tx
	p.ty = ty
	//p.DfsRec(x, y)
}

type pos struct {
	x, y int
}

var deltas = []pos{
	{-1, 0},
	{1, 0},
	{0, 1},
	{0, -1},
}

//func (p Pather) Bfs(x, y int, pathSoFar []pos) (found bool, path []pos) {
//	if x < 0 || x >= p.level.width || y < 0 || y >= p.level.height {
//		return false, nil
//	}
//
//	if p.HasFlag(PatherFlag_Visited, x, y) {
//		return false, nil
//	}
//
//	p.data[x][y] = p.data[x][y] | PatherFlag_Visited
//
//	if x == p.tx && y == p.ty {
//		return true, make([]pos, 0)
//	}
//
//	for _, d := range deltas {
//		dx, dy := d.x, d.y
//		found, path := p.Bfs(x+dx, y+dy)
//		if found {
//			p.data[x][y] = p.data[x][y] | PatherFlag_Path
//			return true, append(path, pos{x, y})
//		}
//	}
//
//	return false, nil
//}

func (p Pather) DrawDebug(g *Game) {

	if p.collisionBoxes == nil {
		p.collisionBoxes = make([]*DebugCollBox, 0)
		for x := 0; x < p.level.width; x++ {
			for y := 0; y < p.level.height; y++ {
				if !p.HasFlag(x, y, PatherFlag_Visited) || p.HasFlag(x, y, PatherFlag_Path) {
					continue
				}

				newBox := NewBox(
					vector2.Vector2{
						(float64(x) + 0.5) * BoxSize,
						(float64(y) + 0.5) * BoxSize,
					},
					vector2.Vector2{
						X: BoxSize,
						Y: BoxSize,
					},
				)

				color := 0
				p.collisionBoxes = append(p.collisionBoxes, NewDebugCollBox(
					newBox,
					rgba(color),
				),
				)
			}
		}
	}

	g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, p.collisionBoxes...)
}

func NewPather(level *Level) *Pather {
	p := &Pather{
		level: level,
		data:  make([][]int, level.width*level.height),
	}

	for x := 0; x < level.width; x++ {
		p.data[x] = make([]int, level.height)
	}

	return p
}
