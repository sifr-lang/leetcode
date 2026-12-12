package main

import (
	"cmp"
	"container/heap"
	"slices"
)

func findMaximizedCapital(k, w int, profits, capital []int) int {
	type job struct{ cost, profit int }
	jobs := make([]job, len(profits))
	for i, p := range profits {
		jobs[i] = job{capital[i], p}
	}
	slices.SortFunc(jobs, func(a, b job) int { return cmp.Compare(a.cost, b.cost) })
	var available maxHeap
	i := 0
	for range k {
		for i < len(jobs) && jobs[i].cost <= w {
			heap.Push(&available, jobs[i].profit)
			i++
		}
		if len(available) == 0 {
			break
		}
		w += heap.Pop(&available).(int)
	}
	return w
}

type maxHeap []int

func (h maxHeap) Len() int { return len(h) }

func (h maxHeap) Less(i, j int) bool { return h[i] > h[j] }

func (h maxHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *maxHeap) Push(x any) { *h = append(*h, x.(int)) }

func (h *maxHeap) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
