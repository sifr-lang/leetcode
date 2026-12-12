package main

import (
	"cmp"
	"container/heap"
	"slices"
)

func getOrder(tasks [][]int) []int {
	for i, t := range tasks {
		tasks[i] = append(t, i)
	}
	slices.SortFunc(tasks, func(a, b []int) int { return cmp.Compare(a[0], b[0]) })
	var ready jobs
	var order []int
	time, i := 0, 0
	for i < len(tasks) || len(ready) > 0 {
		if len(ready) == 0 {
			time = max(time, tasks[i][0])
		}
		for i < len(tasks) && tasks[i][0] <= time {
			heap.Push(&ready, job{tasks[i][1], tasks[i][2]})
			i++
		}
		next := heap.Pop(&ready).(job)
		time += next.duration
		order = append(order, next.index)
	}
	return order
}

type job struct{ duration, index int }

type jobs []job

func (h jobs) Len() int { return len(h) }

func (h jobs) Less(i, j int) bool {
	return h[i].duration < h[j].duration || h[i].duration == h[j].duration && h[i].index < h[j].index
}

func (h jobs) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *jobs) Push(x any) { *h = append(*h, x.(job)) }

func (h *jobs) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
