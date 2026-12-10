package shared

import "maps"

type Set[T comparable] map[T]struct{}

func (s Set[T]) First() T {
	var v T
	for v = range s {
		break
	}
	return v
}

func (s Set[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s Set[T]) Remove(v T) {
	delete(s, v)
}

func (s Set[T]) Clone() Set[T] {
	return maps.Clone(s)
}

func (s Set[T]) Has(v T) bool {
	_, ok := s[v]
	return ok
}

func (s Set[T]) Contains(o Set[T]) bool {
	for v := range o {
		if !s.Has(v) {
			return false
		}
	}

	return true
}

func (s Set[T]) Disjoint(o Set[T]) bool {
	for v := range o {
		if s.Has(v) {
			return false
		}
	}

	return true
}

func (s Set[T]) Diff(o Set[T]) Set[T] {
	out := Set[T]{}
	for v := range s {
		if !o.Has(v) {
			out.Add(v)
		}
	}

	return out
}
