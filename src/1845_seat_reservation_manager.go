package main

import "container/heap"

type SeatManager struct{ seats minHeap }

func Constructor(n int) SeatManager {
	var manager SeatManager
	for i := 1; i <= n; i++ {
		heap.Push(&manager.seats, i)
	}
	return manager
}

func (m *SeatManager) Reserve() int { return heap.Pop(&m.seats).(int) }

func (m *SeatManager) Unreserve(seat int) { heap.Push(&m.seats, seat) }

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
