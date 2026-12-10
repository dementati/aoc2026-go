package shared

type UnionFind[T comparable] struct {
	u map[T]T
	s map[T]int
}

func NewUnionFind[T comparable]() UnionFind[T] {
	return UnionFind[T]{
		u: map[T]T{},
		s: map[T]int{},
	}
}

func (u UnionFind[T]) Find(id T) T {
	if _, ok := u.u[id]; !ok {
		u.u[id] = id
		u.s[id] = 1
	}

	for u.u[id] != id {
		u.u[id] = u.u[u.u[id]]
		u.s[id] = u.s[u.u[id]]
		id = u.u[id]
	}
	return id
}

func (u UnionFind[T]) Size(id T) int {
	return u.s[id]
}

func (u UnionFind[T]) Union(a, b T) {
	ida := u.Find(a)
	idb := u.Find(b)
	sa := u.s[ida]
	sb := u.s[idb]
	u.u[u.Find(a)] = u.Find(b)
	u.s[u.Find(a)] = sa + sb
	u.s[u.Find(b)] = sa + sb
}

func (u UnionFind[T]) Groups() map[T][]T {
	groups := map[T][]T{}

	for p := range u.u {
		root := u.Find(p)
		groups[root] = append(groups[root], p)
	}

	return groups
}
