package shooter

import "image/color"

type DebugCollBox struct {
	*Box
	color *color.RGBA
}

func NewDebugCollBox(box *Box, col *color.RGBA) *DebugCollBox {
	return &DebugCollBox{
		Box:   box,
		color: col,
	}
}

type Debug struct {
	actorCollisionDebugBoxes []*DebugCollBox
	debugTimes               *DebugTimes
	debugSlowdown            int
	debugText                bool
	debugLines               []*debugLine
	patherDebugModeVisited   bool
	patherDebugModeValid     bool
	patherDebugModePath      bool
}

type DebugTimes struct {
	time1_bulletHolder_clean int64
	time2_UpdatePlayer       int64
	time3_UpdateBullets      int64
	time4_UpdateBoxes        int64
	time5_UpdateEnemies      int64
}
