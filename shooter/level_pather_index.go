package shooter

type PatherIndex struct {
	data              [][]int
	pather            *Pather
	jumpHeightBlocks  int
	needsReindex      bool
	playerSizeYBlocks int
}

func (p *Pather) GetIndexCached(params PatherIndexParams) *PatherIndex {
	idx, ok := PatherIndexesCache[params]
	if !ok {
		idx = NewIndex(p, params)
		idx.createIndex()
	}
	PatherIndexesCache[params] = idx
	return idx
}

var PatherIndexesCache map[PatherIndexParams]*PatherIndex = make(map[PatherIndexParams]*PatherIndex)

type PatherIndexParams struct {
	playerSizeYBlocks int
	jumpHeightBlocks  int
}

func NewIndex(pather *Pather, params PatherIndexParams) *PatherIndex {
	i := &PatherIndex{
		pather:            pather,
		playerSizeYBlocks: params.playerSizeYBlocks,
		jumpHeightBlocks:  params.jumpHeightBlocks,
		data:              make([][]int, pather.level.width*pather.level.height),
	}

	for x := 0; x < pather.level.width; x++ {
		i.data[x] = make([]int, pather.level.height)
	}

	return i
}

type PatherIndexFlag int

const (
	PatherIndexFlag_ValidPath PatherIndexFlag = 1
)

func (i *PatherIndex) HasFlag(x int, y int, flag PatherIndexFlag) bool {
	v := i.data[x][y]
	return (v & int(flag)) != 0
}

func (i *PatherIndex) createIndex() {
	for x := 0; x < i.pather.level.width; x++ {
		for y := 0; y < i.pather.level.height; y++ {
			i.data[x][y] = 0
		}
	}

	for x := 0; x < i.pather.level.width; x++ {
		for y := 0; y < i.pather.level.height; y++ {
			if !i.pather.level.passable(x, y) {
				continue
			}

			jumpable := false
			for jh := 1; jh <= i.jumpHeightBlocks; jh++ {
				if i.pather.level.standable(x, y+jh) {
					jumpable = true
					break
				}
			}
			if !jumpable {
				continue
			}

			valid := true
			for fy := 1; fy < i.playerSizeYBlocks; fy++ {
				if !i.pather.level.passable(x, y-fy) {
					// passable
					valid = false
					break
				}
			}

			if valid {
				i.data[x][y] = i.data[x][y] | int(PatherIndexFlag_ValidPath)
			}
		}
	}

}
