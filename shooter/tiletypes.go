package shooter

import (
	"image/color"
)

type TT struct {
	color  color.RGBA
	flags  int
	health int
}

func (tt TT) HasFlag(flag int) bool {
	return (flag & tt.flags) != 0
}

const (
	TTF_Air                = 1
	TTF_Pinned             = 2
	TTF_Glass              = 4
	TTF_Stairs             = 8
	TTF_DestroysIntoStairs = 16
	TTF_SpawnDefender      = 32
	TTF_SpawnAssaulter     = 64
)

func rgba(c int) *color.RGBA {
	return &color.RGBA{
		uint8(((c >> 16) & 0xff)),
		uint8(((c >> 8) & 0xff)),
		uint8(((c >> 0) & 0xff)),
		0xff,
	}
}

var tileTypes map[color.RGBA]TT

func TileTypes() map[color.RGBA]TT {
	if tileTypes == nil {
		tileTypes = map[color.RGBA]TT{
			*rgba(0xffffff): TT{
				color: color.RGBA{255, 0, 255, 0},
				flags: TTF_Air,
			},
			*rgba(0x000000): TT{
				color:  color.RGBA{0x99, 0x99, 0x99, 0xff},
				flags:  TTF_DestroysIntoStairs | TTF_Pinned,
				health: 100,
			},
			*rgba(0x0000ff): TT{
				color:  color.RGBA{0x99, 0x99, 0xff, 0xff},
				flags:  TTF_Glass,
				health: 1,
			},

			*rgba(0xaa5500): TT{
				color:  *rgba(0x804000),
				flags:  0,
				health: 20,
			},

			*rgba(0x555555): TT{
				color:  *rgba(0x555555),
				flags:  TTF_Stairs,
				health: 10000,
			},

			*rgba(0xff8800): TT{
				color:  *rgba(0xff8800),
				health: 10,
			},

			*rgba(0x331100): TT{
				color:  *rgba(0x331100),
				health: 1,
				flags:  TTF_Air,
			},

			*rgba(0xaaffaa): TT{
				color:  *rgba(0xaaffaa),
				health: 1,
				flags:  TTF_Air,
			},
			*rgba(0x55ff55): TT{
				color:  *rgba(0x55ff55),
				health: 10,
			},

			// spawn points
			*rgba(0xff0000): TT{
				color: *rgba(0xff0000),
				flags: TTF_SpawnDefender | TTF_Air,
			},

			*rgba(0x00ff00): TT{
				flags: TTF_SpawnAssaulter | TTF_Air,
			},
		}

	}
	return tileTypes
}
