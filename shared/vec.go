package shared

type Vec struct {
	X int
	Y int
}

func (v Vec) Abs() Vec {
	return Vec{Abs(v.X), Abs(v.Y)}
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
