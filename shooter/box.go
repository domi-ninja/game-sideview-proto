package shooter

import (
	"image/color"
	"math"

	"github.com/deeean/go-vector/vector2"
)

type Line struct {
	start vector2.Vector2
	end   vector2.Vector2
	col   color.RGBA
}

type Box struct {
	pos  *vector2.Vector2
	size *vector2.Vector2
	//halfSize *vector2.Vector2
	contact [4]*Box
}

func NewBox(pos, size vector2.Vector2) *Box {
	return &Box{
		pos:  &pos,
		size: &size,

		//halfSize: bulletSize.MulScalar(0.5),
	}
}

func (box *Box) Start() vector2.Vector2 {
	halfSize := box.size.MulScalar(0.5)
	return vector2.Vector2{
		X: box.pos.X - halfSize.X,
		Y: box.pos.Y - halfSize.Y,
	}
}

func (box *Box) End() vector2.Vector2 {
	halfSize := box.size.MulScalar(0.5)
	return vector2.Vector2{
		X: box.pos.X + halfSize.X,
		Y: box.pos.Y + halfSize.Y,
	}
}

func (box *Box) IsAround(pos *vector2.Vector2) bool {
	return pos.X >= box.Start().X && pos.X <= box.End().X &&
		pos.Y >= box.Start().Y && pos.Y <= box.End().Y
}

func (box *Box) Overlaps(b2 *Box) bool {
	A := []float64{box.Start().X, box.Start().Y, box.End().X, box.End().Y}
	B := []float64{b2.Start().X, b2.Start().Y, b2.End().X, b2.End().Y}
	// True if intersecting
	return !(A[0] > B[2] || A[2] < B[0] || A[1] > B[3] || A[3] < B[1])
}

func (box *Box) Clone() *Box {
	clone := NewBox(*box.pos, *box.size)
	return clone
}

func (box *Box) Corners() []vector2.Vector2 {
	return []vector2.Vector2{
		{
			X: box.Start().X,
			Y: box.Start().Y,
		},
		{
			X: box.End().X,
			Y: box.Start().Y,
		},
		{
			X: box.End().X,
			Y: box.End().Y,
		},
		{
			X: box.Start().X,
			Y: box.End().Y,
		},
	}
}

const largeNum = 1000000

func (box *Box) BoxCollisionShortestDistance(boxes []*Box) vector2.Vector2 {
	Assert(len(boxes) > 0)
	minDist := &vector2.Vector2{
		X: largeNum,
		Y: largeNum,
	}
	for _, b2 := range boxes {
		distance := box.Distance(b2)
		if math.Abs(distance.X) < math.Abs(minDist.X) {
			minDist.X = distance.X
		}
		if math.Abs(distance.Y) < math.Abs(minDist.Y) {
			minDist.Y = distance.Y
		}
	}

	Assert(minDist.X != largeNum)
	Assert(minDist.Y != largeNum)
	return *minDist
}

func (box *Box) Distance(b2 *Box) vector2.Vector2 {
	shortest := vector2.Vector2{
		X: largeNum,
		Y: largeNum,
	}
	for _, c1 := range box.Corners() {
		for _, c2 := range b2.Corners() {
			d := c1.Sub(&c2)
			if d.Magnitude() < shortest.Magnitude() {
				shortest = *d
			}
		}
	}

	Assert(shortest.X != largeNum)
	Assert(shortest.Y != largeNum)
	return shortest
}

func RayVsRect(ray_origin *vector2.Vector2, ray_dir *vector2.Vector2, target *Box) (
	collides bool,
	contact_point *vector2.Vector2,
	contact_normal *vector2.Vector2,
	t_hit_near float64) {

	contact_normal = &vector2.Vector2{0, 0}
	contact_point = &vector2.Vector2{0, 0}

	// Cache division
	invdir := vector2.New(1., 1.).Div(ray_dir) // 1.0 / ray_dir;

	// Calculate intersections with rectangle bounding axes
	ts := target.Start()
	te := target.End()
	t_near := (ts.Sub(ray_origin)).Mul(invdir)
	t_far := (te.Sub(ray_origin)).Mul(invdir)

	// misses
	if math.IsNaN(t_far.Y) || math.IsNaN(t_far.X) {
		return
	}
	if math.IsNaN(t_near.Y) || math.IsNaN(t_near.X) {
		return
	}

	// Sort distances
	if t_near.X > t_far.X {
		t_near.X, t_far.X = t_far.X, t_near.X
	}
	if t_near.Y > t_far.Y {
		t_near.Y, t_far.Y = t_far.Y, t_near.Y
	}

	// Early rejection
	if t_near.X > t_far.Y || t_near.Y > t_far.X {
		return
	}

	// Closest 'time' will be the first contact
	t_hit_near = math.Max(t_near.X, t_near.Y)

	// Furthest 'time' is contact on opposite side of target
	t_hit_far := math.Min(t_far.X, t_far.Y)

	// Reject if ray direction is pointing away from object
	if t_hit_far < 0 {
		return
	}

	collides = true

	// Contact point of collision from parametric line equation
	contact_point = ray_origin.Add(ray_dir.MulScalar(t_hit_near))

	if t_near.X > t_near.Y {
		if invdir.X < 0 {
			contact_normal = &vector2.Vector2{
				1, 0,
			}
		} else {
			contact_normal = &vector2.Vector2{
				-1, 0,
			}
		}

	} else if t_near.X < t_near.Y {
		if invdir.Y < 0 {
			contact_normal = &vector2.Vector2{
				0, 1,
			}
		} else {
			contact_normal = &vector2.Vector2{
				0, -1,
			}
		}
	}

	// Note if t_near == t_far, collision is principly in a diagonal
	// so pointless to resolve. By returning a CN={0,0} even though its
	// considered a hit, the resolver wont change anything.
	return
}
