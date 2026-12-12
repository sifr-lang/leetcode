package main

import "container/heap"

func lastStoneWeight(stones []int) int {
	var queue maxHeap
	for _, x := range stones {
		heap.Push(&queue, x)
	}
	for len(queue) > 1 {
		a, b := heap.Pop(&queue).(int), heap.Pop(&queue).(int)
		if a != b {
			heap.Push(&queue, a-b)
		}
	}
	if len(queue) == 0 {
		return 0
	}
	return queue[0]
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
