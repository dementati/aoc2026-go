package shared

import (
	"container/heap"
	"fmt"
	"math"
)

type item[T comparable] struct {
	i T
	f float64
}

type pq[T comparable] []item[T]

func (h pq[T]) Len() int {
	return len(h)
}

func (h pq[T]) Less(i, j int) bool {
	return h[i].f < h[j].f
}

func (h pq[T]) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *pq[T]) Push(x any) { *h = append(*h, x.(item[T])) }
func (h *pq[T]) Pop() any {
	old := *h
	n := len(old)
	it := old[n-1]
	*h = old[:n-1]
	return it
}

func FindPath[T comparable](
	start, goal T,
	h func(x T) float64,
	neighbours func(x T) []T,
	cost func(x, y T) float64,
) ([]T, error) {
	open := &pq[T]{}
	g := map[T]float64{}
	g[start] = 0
	heap.Push(open, item[T]{i: start, f: h(start)})
	cameFrom := map[T]T{}

	for open.Len() > 0 {
		current := heap.Pop(open).(item[T]).i

		if current == goal {
			return reconstruct(cameFrom, current), nil
		}

		for _, n := range neighbours(current) {
			if _, ok := g[n]; !ok {
				g[n] = math.Inf(1)
			}

			tentative := g[current] + cost(current, n)
			if tentative < g[n] {
				cameFrom[n] = current
				g[n] = tentative
				heap.Push(open, item[T]{i: n, f: g[n] + h(n)})
			}
		}
	}

	return nil, fmt.Errorf("no path found")
}

func reconstruct[T comparable](cameFrom map[T]T, node T) []T {
	path := []T{node}
	for node, ok := cameFrom[node]; ok; node, ok = cameFrom[node] {
		path = append(path, node)
	}
	return path
}
