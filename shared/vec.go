package shared

import "math"

type Vec struct {
	X int
	Y int
}

var (
	Zero  = Vec{X: 0, Y: 0}
	Up    = Vec{X: 0, Y: -1}
	Down  = Vec{X: 0, Y: 1}
	Left  = Vec{X: -1, Y: 0}
	Right = Vec{X: 1, Y: 0}
)

func (v Vec) Left() Vec {
	return v.Add(Left)
}

func (v Vec) Right() Vec {
	return v.Add(Right)
}

func (v Vec) Up() Vec {
	return v.Add(Up)
}

func (v Vec) Down() Vec {
	return v.Add(Down)
}

func (v Vec) Abs() Vec {
	return Vec{Abs(v.X), Abs(v.Y)}
}

func (v Vec) Factors() []float64 {
	return []float64{float64(v.X), float64(v.Y)}
}

func (v Vec) Sdiv(n int) Vec {
	return Vec{v.X / n, v.Y / n}
}

func (v Vec) Add(o Vec) Vec {
	return Vec{v.X + o.X, v.Y + o.Y}
}

func (v Vec) Sub(o Vec) Vec {
	return Vec{v.X - o.X, v.Y - o.Y}
}

func (v Vec) Mul(o Vec) Vec {
	return Vec{v.X * o.X, v.Y * o.Y}
}

func (v Vec) Div(o Vec) Vec {
	return Vec{v.X / o.X, v.Y / o.Y}
}

func (v Vec) Manhattan(o Vec) int {
	return Abs(v.X-o.X) + Abs(v.Y-o.Y)
}

func (v Vec) Euclidean(o Vec) float64 {
	return math.Sqrt(math.Pow(float64(v.X-o.X), 2) + math.Pow(float64(v.Y-o.Y), 2))
}
