package shooter

type Pather struct {
	data  [][]int
	level *Level
}

func (p *Pather) HasFlag(x int, y int, flag int) bool {
	return (p.data[x][y] & flag) != 0
}

const (
	PatherFlag_Visited  = 1
	PatherFlag_Passable = 2
)

func (p Pather) Dfs(tx, ty int) {
	p.DfsRec(tx, ty)
}

type delta struct {
	x, y int
}

var deltas = []delta{
	{-1, 0},
	{1, 0},
	{0, 1},
	{0, -1},
}

func (p Pather) DfsRec(x, y int) {
	for _, d := range deltas {
		dx, dy := d.x, d.y
		if p.HasFlag(PatherFlag_Visited) {
			continue
		}
		neighbours := p.traverse(x, y)
	}
}

func (p Pather) DrawDebug(g *Game) {
	for x := 0; x < p.level.width; x++ {
		for y := 0; y < p.level.width; y++ {
			tile := p.level.GetBoxSafe(x, y)
			if tile == nil {
				continue
			}
			if p.HasFlag(x, y, PatherFlag_Air) {
				g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, NewDebugCollBox(
					tile.Box,
					rgba(0xff0000),
				))
			}
		}
	}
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
