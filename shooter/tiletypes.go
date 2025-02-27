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
	TTF_Glass              = 2
	TTF_Stairs             = 4
	TTF_DestroysIntoStairs = 8
	TTF_SpawnDefender      = 16
	TTF_SpawnAssault       = 32
	TTF_SpawnThird         = 64
	TTF_Pinned             = 512
)

var stairs = TT{
	color:  *rgba(0x555555),
	flags:  TTF_Stairs,
	health: 10000,
}

func TTs() map[color.RGBA]TT {
	return map[color.RGBA]TT{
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

		*rgba(0x555555): stairs,

		*rgba(0xffffff): TT{
			color: *rgba(0xff00ff),
			flags: TTF_Air,
		},

		*rgba(0xff0000): TT{
			color: *rgba(0xff0000),
			flags: TTF_SpawnDefender | TTF_Air,
		},

		*rgba(0xff8800): TT{
			color:  *rgba(0xff8800),
			health: 10,
		},
	}
}

func rgba(c int) *color.RGBA {
	return &color.RGBA{
		uint8(((c >> 16) & 0xff)),
		uint8(((c >> 8) & 0xff)),
		uint8(((c >> 0) & 0xff)),
		0xff,
	}
}
