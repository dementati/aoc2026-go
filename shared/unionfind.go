package shared

type UnionFind[T comparable] map[T]T

func (u UnionFind[T]) Find(id T) T {
	if _, ok := u[id]; !ok {
		u[id] = id
	}

	for u[id] != id {
		u[id] = u[u[id]]
		id = u[id]
	}
	return id
}

func (u UnionFind[T]) Union(a, b T) {
	u[u.Find(a)] = u.Find(b)
}

func (u UnionFind[T]) Groups() map[T][]T {
	groups := map[T][]T{}

	for p := range u {
		root := u.Find(p)
		groups[root] = append(groups[root], p)
	}

	return groups
}
