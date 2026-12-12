package main

import "container/heap"

type MedianFinder struct{ lower, upper minHeap }

func Constructor() MedianFinder { return MedianFinder{} }

// Negate the lower half to keep its largest element at the root.
func (m *MedianFinder) AddNum(num int) {
	if len(m.upper) > 0 && num > m.upper[0] {
		heap.Push(&m.upper, num)
	} else {
		heap.Push(&m.lower, -num)
	}
	if len(m.lower) > len(m.upper)+1 {
		heap.Push(&m.upper, -heap.Pop(&m.lower).(int))
	}
	if len(m.upper) > len(m.lower)+1 {
		heap.Push(&m.lower, -heap.Pop(&m.upper).(int))
	}
}

func (m *MedianFinder) FindMedian() float64 {
	if len(m.upper) > len(m.lower) {
		return float64(m.upper[0])
	}
	if len(m.lower) > len(m.upper) {
		return float64(-m.lower[0])
	}
	return float64(m.upper[0]-m.lower[0]) / 2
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
