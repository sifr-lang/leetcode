package main

import (
	"cmp"
	"container/heap"
	"slices"
)

func maxPerformance(n int, speed, efficiency []int, k int) int {
	type engineer struct{ eff, speed int }
	team := make([]engineer, n)
	for i := range n {
		team[i] = engineer{efficiency[i], speed[i]}
	}
	slices.SortFunc(team, func(a, b engineer) int { return cmp.Or(cmp.Compare(b.eff, a.eff), cmp.Compare(b.speed, a.speed)) })
	var speeds minHeap
	sum, best := 0, 0
	for _, e := range team {
		if len(speeds) == k {
			sum -= heap.Pop(&speeds).(int)
		}
		sum += e.speed
		heap.Push(&speeds, e.speed)
		best = max(best, sum*e.eff)
	}
	return best % 1_000_000_007
}

type minHeap []int

func (h minHeap) Len() int { return len(h) }

func (h minHeap) Less(i, j int) bool { return h[i] < h[j] }

func (h minHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *minHeap) Push(x any) { *h = append(*h, x.(int)) }

func (h *minHeap) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
