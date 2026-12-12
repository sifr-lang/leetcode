package main

import "container/heap"

func isNStraightHand(hand []int, groupSize int) bool {
	if len(hand)%groupSize != 0 {
		return false
	}
	counts := map[int]int{}
	for _, x := range hand {
		counts[x]++
	}
	var keys minHeap
	for x := range counts {
		heap.Push(&keys, x)
	}
	for len(keys) > 0 {
		start := keys[0]
		for x := start; x < start+groupSize; x++ {
			if counts[x] == 0 {
				return false
			}
			counts[x]--
			if counts[x] == 0 {
				if keys[0] != x {
					return false
				}
				heap.Pop(&keys)
			}
		}
	}
	return true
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
