package main

import (
	"cmp"
	"container/heap"
)

func kClosest(points [][]int, k int) [][]int {
	var queue distances
	for _, p := range points {
		x, y := p[0], p[1]
		heap.Push(&queue, point{x*x + y*y, x, y})
	}
	var result [][]int
	for range min(k, len(queue)) {
		p := heap.Pop(&queue).(point)
		result = append(result, []int{p.x, p.y})
	}
	return result
}

type point struct{ dist, x, y int }

type distances []point

func (h distances) Len() int { return len(h) }

func (h distances) Less(i, j int) bool {
	return cmp.Or(cmp.Compare(h[i].dist, h[j].dist), cmp.Compare(h[i].x, h[j].x), cmp.Compare(h[i].y, h[j].y)) < 0
}

func (h distances) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *distances) Push(x any) { *h = append(*h, x.(point)) }

func (h *distances) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
