package main

import (
	"container/heap"
	"math"
)

func minimumEffortPath(heights [][]int) int {
	rows, cols := len(heights), len(heights[0])
	dist := make([][]int, rows)
	for i := range dist {
		dist[i] = make([]int, cols)
		for j := range cols {
			dist[i][j] = math.MaxInt
		}
	}
	dist[0][0] = 0
	queue := paths{{0, 0, 0}}
	for len(queue) > 0 {
		p := heap.Pop(&queue).(path)
		if p.i == rows-1 && p.j == cols-1 {
			return p.cost
		}
		if p.cost > dist[p.i][p.j] {
			continue
		}
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			i, j := p.i+d[0], p.j+d[1]
			if i < 0 || i >= rows || j < 0 || j >= cols {
				continue
			}
			diff := heights[i][j] - heights[p.i][p.j]
			cost := max(p.cost, diff, -diff)
			if cost < dist[i][j] {
				dist[i][j] = cost
				heap.Push(&queue, path{i, j, cost})
			}
		}
	}
	return -1
}

type path struct{ i, j, cost int }

type paths []path

func (h paths) Len() int { return len(h) }

func (h paths) Less(i, j int) bool { return h[i].cost < h[j].cost }

func (h paths) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *paths) Push(x any) { *h = append(*h, x.(path)) }

func (h *paths) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
