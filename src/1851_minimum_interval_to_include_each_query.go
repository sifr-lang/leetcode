package main

import (
	"container/heap"
	"slices"
)

func minInterval(intervals [][]int, queries []int) []int {
	slices.SortFunc(intervals, slices.Compare[[]int])
	ordered := slices.Clone(queries)
	slices.Sort(ordered)
	var queue spans
	answers := map[int]int{}
	i := 0
	for _, q := range ordered {
		for i < len(intervals) && intervals[i][0] <= q {
			v := intervals[i]
			heap.Push(&queue, span{v[1] - v[0] + 1, v[1]})
			i++
		}
		for len(queue) > 0 && queue[0].end < q {
			heap.Pop(&queue)
		}
		answers[q] = -1
		if len(queue) > 0 {
			answers[q] = queue[0].length
		}
	}
	result := make([]int, len(queries))
	for i, q := range queries {
		result[i] = answers[q]
	}
	return result
}

type span struct{ length, end int }

type spans []span

func (h spans) Len() int { return len(h) }

func (h spans) Less(i, j int) bool {
	return h[i].length < h[j].length || h[i].length == h[j].length && h[i].end < h[j].end
}

func (h spans) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *spans) Push(x any) { *h = append(*h, x.(span)) }

func (h *spans) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
