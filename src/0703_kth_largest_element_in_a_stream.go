package main

import "container/heap"

type KthLargest struct {
	k      int
	values minHeap
}

func Constructor(k int, nums []int) KthLargest {
	stream := KthLargest{k: k}
	for _, n := range nums {
		stream.Add(n)
	}
	return stream
}

func (s *KthLargest) Add(val int) int {
	heap.Push(&s.values, val)
	if len(s.values) > s.k {
		heap.Pop(&s.values)
	}
	return s.values[0]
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
