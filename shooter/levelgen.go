package shooter

import (
	"image/color"
	"image/png"
	"log"
	"math/rand/v2"
	"os"

	"github.com/jakecoffman/cp/v2"
	"github.com/jakecoffman/cpebiten"
)

type Level struct {
	width, height int
	data          []*TT
	boxes         []*cp.Shape
}

const BoxSize = 10

func NewLevel(width, height int) *Level {
	l := &Level{
		width:  width,
		height: height,
		data:   make([]*TT, width*height),
		boxes:  make([]*cp.Shape, width*height),
	}

	return l
}

// fuck you
func ColorShit(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()

	return color.RGBA{
		R: uint8(r),
		G: uint8(g),
		B: uint8(b),
		A: uint8(a),
	}
}

func LevelFromImage(filename string) *Level {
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
	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			c := ColorShit(png.At(x, y))

			pos := level.Pos(x, y)
			if pos == -1 {
				continue
			}

			tt, exists := TTs()[c]
			if !exists {
				continue
			}
			//log.Print(tt)
			level.data[pos] = &tt

		}
	}
	return level
}

func (l *Level) Pos(x, y int) int {
	if x < 0 || y < 0 || x >= l.width || y >= l.height {
		return -1
	}
	return y + x*l.height
}

type TT struct {
	color color.RGBA
	flags int
}

func (tt TT) HasFlag(flag int) bool {
	return ((1 << flag) & tt.flags) != 0
}

const (
	TTF_Glass = iota
)

func (l *Level) Noise() []float64 {
	level := make([]float64, l.width*l.height)
	for i := range level {
		level[i] = rand.Float64()
	}

	return level
}

func (l *Level) GenerateBoxes(space *cp.Space, ground *cp.Shape) {
	mass := 1.0

	Assert(len(l.data) > 0)
	Assert(l.Pos(l.width, l.height) < len(l.data))
	for x := 0; x < l.width; x++ {
		for y := 0; y < l.height; y++ {
			l.boxes[l.Pos(x, y)] = nil
			if l.data[l.Pos(x, y)] != nil {
				pos := cp.Vector{float64(x) * BoxSize, float64(y) * BoxSize}
				box := cpebiten.AddBox(space, pos, mass, BoxSize, BoxSize)
				l.boxes[l.Pos(x, y)] = box
				//vectors := []cp.Vector{
				//	cp.Vector{
				//		X: -1,
				//		Y: 0,
				//	},
				//	cp.Vector{
				//		X: 1,
				//		Y: 0,
				//	},
				//	cp.Vector{
				//		X: 0,
				//		Y: -1,
				//	},
				//	cp.Vector{
				//		X: 0,
				//		Y: 1,
				//	},
				//}
				//for _, v := range vectors {
				//	pos2 := l.Pos(x+int(v.X), y+int(v.Y))
				//	if pos2 == -1 {
				//		continue
				//	}
				//	otherBox := l.boxes[pos2]
				//	if otherBox == nil {
				//		continue
				//	}
				//	//
				//	constraint := space.AddConstraint(cp.NewPivotJoint(
				//		box.Body(), otherBox.Body(), box.CenterOfGravity()))
				//	constraint.SetMaxForce(9000)
				//	constraint.PostSolve = BreakableJointPostSolve
				//	constraint.SetCollideBodies(true)
				//
				//}

				constraint1 := space.AddConstraint(cp.NewPivotJoint(box.Body(), ground.Body(), ground.CenterOfGravity()))
				constraint1.SetMaxForce(9000)
				constraint1.PostSolve = BreakableJointPostSolve
				constraint1.SetCollideBodies(true)
			}
		}
	}
}

func BreakableJointPostSolve(joint *cp.Constraint, space *cp.Space) {
	dt := space.TimeStep()

	// Convert the impulse to a force by dividing it by the timestep.
	force := joint.Class.GetImpulse() / dt
	maxForce := joint.MaxForce()

	// If the force is almost as big as the joint's max force, break it.
	if force > 0.9*maxForce {
		space.AddPostStepCallback(BreakableJointPostStepRemove, joint, nil)
	}
}

func BreakableJointPostStepRemove(space *cp.Space, joint interface{}, _ interface{}) {
	space.RemoveConstraint(joint.(*cp.Constraint))
}
