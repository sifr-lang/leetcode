package main

import "container/heap"

func furthestBuilding(heights []int, bricks, ladders int) int {
	var climbs maxHeap
	for i := 0; i+1 < len(heights); i++ {
		diff := heights[i+1] - heights[i]
		if diff <= 0 {
			continue
		}
		bricks -= diff
		heap.Push(&climbs, diff)
		if bricks < 0 {
			if ladders == 0 {
				return i
			}
			ladders--
			bricks += heap.Pop(&climbs).(int)
		}
	}
	return len(heights) - 1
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
