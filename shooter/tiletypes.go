package shooter

import (
	"image/color"
)

func (tt TT) HasFlag(flag int) bool {
	return (flag & tt.flags) != 0
}

const (
	TTF_Air    = 1
	TTF_Glass  = 2
	TTF_Stairs = 4
)

func TTs() map[color.RGBA]TT {
	return map[color.RGBA]TT{
		color.RGBA{0, 0, 0, 0xff}: TT{
			color: color.RGBA{0x99, 0x99, 0x99, 0xff},
			flags: 0,
		},
		color.RGBA{0, 0, 0xff, 0xff}: TT{
			color: color.RGBA{0x99, 0x99, 0xff, 0xff},
			flags: TTF_Glass | 0,
		},

		*rgba(0xaa5500): TT{
			color: *rgba(0x804000),
			flags: TTF_Glass | 0,
		},

		*rgba(0x555555): TT{
			color: *rgba(0x804000),
			flags: TTF_Stairs,
		},

		*rgba(0xffffff): TT{
			color: *rgba(0xffffff),
			flags: TTF_Air,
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
