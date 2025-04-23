package shooter

import (
	"image/color"
	"log"
	"math"
	"math/rand"
	"slices"

	"github.com/deeean/go-vector/vector2"
)

type Pather struct {
	data              [][]int
	level             *Level
	target            vector2.Vector2
	tx                int
	ty                int
	collisionBoxes    []*DebugCollBox
	pathIndexed       bool
	nav               []pos
	currentNavIdx     int
	currentNavIter    int
	currentNavRetries int
	jumpHeightBlocks  int
}

func NewPather(level *Level, jumpHeight int) *Pather {
	p := &Pather{
		level: level,
		data:  make([][]int, level.width*level.height),
	}

	for x := 0; x < level.width; x++ {
		p.data[x] = make([]int, level.height)
	}

	p.jumpHeightBlocks = jumpHeight

	return p
}

type Flag int

const (
	PatherFlag_ValidPath Flag = 1
	PatherFlag_Visited   Flag = 2
	PatherFlag_Path      Flag = 4
)

func (p *Pather) HasFlag(x int, y int, flag Flag) bool {
	v := p.data[x][y]
	return (v & int(flag)) != 0
}

func (p *Pather) SetTarget(start vector2.Vector2, target vector2.Vector2) {

	ok, gx, gy := p.level.PosFromCoords(start.X, start.Y)
	ok2, gx2, gy2 := p.level.PosFromCoords(target.X, target.Y)
	p.tx = gx2
	p.ty = gy2
	if ok && ok2 {
		log.Print("calcpath", gx, gy, gx2, gy2)
		p.calcPath(gx, gy, gx2, gy2)
	}
}

func (p *Pather) calcPath(x, y, tx, ty int) {
	for x := 0; x < p.level.width; x++ {
		for y := 0; y < p.level.height; y++ {
			p.data[x][y] = p.data[x][y] & int(PatherFlag_ValidPath)
		}
	}

	p.tx = tx
	p.ty = ty
	if !p.pathIndexed {
		p.pathIndexed = true
		p.pathIndex()
	}

	ll := p.Bfs(x, y)
	p.nav = p.navPointsFromTrail(ll)
	for _, np := range p.nav {
		p.data[np.x][np.y] = p.data[np.x][np.y] | int(PatherFlag_Path)
	}

	p.currentNavIdx = 0
	p.currentNavIter = 0
	p.currentNavRetries = 0
}

type pos struct {
	x, y int
	prev *pos
}

var deltas = []pos{
	{-1, 0, nil},
	{1, 0, nil},
	{0, -1, nil},
	{0, 1, nil},
}

func (p Pather) Bfs(x, y int) *pos {
	queue := []*pos{{x, y, nil}}
	timeout := 100000
	found := false
	var currentPos *pos = nil

	for {
		timeout--
		if timeout < 0 {
			break // not found
		}

		if len(queue) > 0 {
			currentPos = queue[0]
			x, y = queue[0].x, queue[0].y
			queue = queue[1:] // next
		} else {
			break // not found
		}

		if x == p.tx && y == p.ty {
			found = true
			break
		}

		if x < 0 || x >= p.level.width || y < 0 || y >= p.level.height {
			continue
		}

		if p.HasFlag(x, y, PatherFlag_Visited) {
			continue
		}

		if !p.HasFlag(x, y, PatherFlag_ValidPath) {
			continue
		}

		p.data[x][y] = p.data[x][y] | int(PatherFlag_Visited)

		for _, d := range deltas {
			x2, y2 := x+d.x, y+d.y

			if x2 < 0 || x2 >= p.level.width || y2 < 0 || y2 >= p.level.height {
				continue
			}

			queue = append(queue, &pos{x2, y2, currentPos})
		}

	}

	if found {
		return currentPos
	}
	return nil
}

func (p *Pather) navPointsFromTrail(ll *pos) []pos {
	navPoints := make([]pos, 0)
	var prev *pos = nil
	for {
		if ll == nil {
			break
		}
		tp := &pos{
			x:    ll.x,
			y:    ll.y,
			prev: prev,
		}
		i := 0
		skipPoint := false
		for !p.level.standable(tp.x, tp.y) {
			i++
			tp.y++
			if i > p.jumpHeightBlocks {
				skipPoint = true
				break
			}
		}
		if !skipPoint {
			navPoints = append(navPoints, *tp)
		}
		prev = tp
		ll = ll.prev
	}

	//dx, dy, pdx, pdy := 0, 0, 0, 0
	//for i, t := range slidDownTrail {
	//	if i == 0 {
	//		continue
	//	}
	//
	//	dx, dy = t.x-t.prev.x, t.y-t.prev.y
	//	if dx != pdx || dy != pdy {
	//		pdx = dx
	//		pdy = dy
	//		navPoints = append(navPoints, t)
	//
	//	}
	//
	//}

	slices.Reverse(navPoints)
	return navPoints
}

func traversable(tt TT) bool {
	return (tt.HasFlag(TTF_Air) ||
		tt.HasFlag(TTF_Stairs))
}

func (p Pather) DrawDebug(g *Game) {
	if p.collisionBoxes == nil {
		p.collisionBoxes = make([]*DebugCollBox, 0)
		for x := 0; x < p.level.width; x++ {
			for y := 0; y < p.level.height; y++ {
				if p.data[x][y] == 0 {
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
				draw := false
				if p.HasFlag(x, y, PatherFlag_Visited) && g.patherDebugModeVisited {
					color += 0x005500
					draw = true
				}
				if p.HasFlag(x, y, PatherFlag_ValidPath) && g.patherDebugModeValid {
					color += 0x330000
					draw = true
				}
				if p.HasFlag(x, y, PatherFlag_Path) && g.patherDebugModePath {
					color += 0x0000ff
					draw = true
				}
				if draw {
					p.collisionBoxes = append(p.collisionBoxes, NewDebugCollBox(
						newBox,
						rgba(color),
					),
					)
				}
			}
		}
	}
	g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, p.collisionBoxes...)

	if g.patherDebugModePath {
		for i, n := range p.nav {
			if i == 0 {
				continue
			}

			s := p.nav[i-1]
			e := n
			col := 0xffffff
			if i < p.currentNavIdx {
				col = 0xff0000
			} else if i > p.currentNavIdx {
				col = 0x0000ff
			}
			g.actorCollisionDebugBoxes = append(g.actorCollisionDebugBoxes, NewDebugCollBox(
				NewBox(*p.level.CoordsFromPos(e.x, e.y), vector2.Vector2{7, 7}),
				rgba(col)))
			g.debugLines = append(g.debugLines, &debugLine{
				*p.level.CoordsFromPos(s.x, s.y),
				*p.level.CoordsFromPos(e.x, e.y),
				rgba(0xff00ff),
			})

		}
	}
}

type debugLine struct {
	start, end vector2.Vector2
	col        *color.RGBA
}

func (p *Pather) pathIndex() {
	for x := 0; x < p.level.width; x++ {
		for y := 0; y < p.level.height; y++ {
			fatUp := 3
			if !p.level.passable(x, y) {
				continue
			}

			jumpable := false
			for jh := 1; jh <= p.jumpHeightBlocks; jh++ {
				if p.level.standable(x, y+jh) {
					jumpable = true
					break
				}
			}
			if !jumpable {
				continue
			}

			valid := true
			for fy := 1; fy < fatUp; fy++ {
				if !p.level.passable(x, y-fy) {
					// passable
					valid = false
					break
				}
			}

			if valid {
				p.data[x][y] = p.data[x][y] | int(PatherFlag_ValidPath)
			}
		}
	}
}

func (p *Pather) Stop() {
	p.nav = []pos{}
}

func (p *Pather) ExecuteGetSteer(reachedBox *Box) (jump, drop, left, right bool) {
	if len(p.nav) == 0 || p.currentNavIdx >= len(p.nav) {
		return
	}

	targetPosGrid := p.nav[p.currentNavIdx]
	targetPos := p.level.CoordsFromPos(targetPosGrid.x, targetPosGrid.y)

	p.currentNavIter++
	if p.currentNavIter > 50 {
		inLevel, x, y := p.level.PosFromCoords(reachedBox.pos.X, reachedBox.pos.Y)
		if inLevel {

			//if targetPos.Y < reachedBox.pos.Y {
			up := rand.Float64() > 0.5
			if up {
				if p.currentNavIdx > 0 {
					p.currentNavIdx--
				}
			} else {
				if p.currentNavIdx <= len(p.nav) {
					p.currentNavIdx++
				}
			}
			p.currentNavIter = 0
			p.currentNavRetries++
			if p.currentNavRetries > 5 {
				p.calcPath(x, y, p.tx, p.ty)
			}
		} else {
			Assert(false)
		}
	}

	targetPos = p.level.CoordsFromPos(targetPosGrid.x, targetPosGrid.y)

	if reachedBox.IsAround(targetPos) {
		//if p.currentNavIdx >= len(p.nav) {
		//	p.Stop()
		//	return
		//}
		p.currentNavIdx++
		p.currentNavIter = 0
		return
	} else {

		if math.Abs(targetPos.X-reachedBox.pos.X) > reachedBox.size.X/2 {
			if targetPos.X > reachedBox.pos.X {
				right = true
			} else {
				left = true
			}
		}

		if math.Abs(targetPos.Y-reachedBox.pos.Y) > reachedBox.size.Y/2 {

			if reachedBox.pos.Y < targetPos.Y {
				drop = true
			}

			if reachedBox.pos.Y > targetPos.Y {
				jump = true
			}
		}
	}
	log.Print("nav:", len(p.nav), " idx:", p.currentNavIdx, " iter:", p.currentNavIter, jump, drop, left, right)

	return
}
