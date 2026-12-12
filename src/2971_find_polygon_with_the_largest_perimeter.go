package main

import "container/heap"

func largestPerimeter(nums []int) int {
	total := 0
	for _, x := range nums {
		total += x
	}
	sides := maxHeap(nums)
	heap.Init(&sides)
	for len(sides) >= 3 {
		if total-sides[0] > sides[0] {
			return total
		}
		total -= heap.Pop(&sides).(int)
	}
	return -1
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
