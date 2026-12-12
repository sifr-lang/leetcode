package main

import "container/heap"

func swimInWater(grid [][]int) int {
	n := len(grid)
	seen := make([][]bool, n)
	for i := range seen {
		seen[i] = make([]bool, n)
	}
	queue := cells{{grid[0][0], 0, 0}}
	seen[0][0] = true
	time := 0
	for len(queue) > 0 {
		p := heap.Pop(&queue).(cell)
		time = max(time, p.height)
		if p.i == n-1 && p.j == n-1 {
			return time
		}
		for _, d := range [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
			i, j := p.i+d[0], p.j+d[1]
			if i >= 0 && i < n && j >= 0 && j < n && !seen[i][j] {
				seen[i][j] = true
				heap.Push(&queue, cell{grid[i][j], i, j})
			}
		}
	}
	return time
}

type cell struct{ height, i, j int }

type cells []cell

func (h cells) Len() int { return len(h) }

func (h cells) Less(i, j int) bool { return h[i].height < h[j].height }

func (h cells) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *cells) Push(x any) { *h = append(*h, x.(cell)) }

func (h *cells) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
