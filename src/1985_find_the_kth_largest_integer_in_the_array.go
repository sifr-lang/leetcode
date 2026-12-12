package main

import (
	"container/heap"
	"strings"
)

func kthLargestNumber(nums []string, k int) string {
	var queue numbers
	for _, s := range nums {
		s = strings.TrimLeft(s, "0")
		if s == "" {
			s = "0"
		}
		heap.Push(&queue, s)
	}
	for range k - 1 {
		heap.Pop(&queue)
	}
	return heap.Pop(&queue).(string)
}

type numbers []string

func (h numbers) Len() int { return len(h) }

func (h numbers) Less(i, j int) bool {
	return len(h[i]) > len(h[j]) || len(h[i]) == len(h[j]) && h[i] > h[j]
}

func (h numbers) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *numbers) Push(x any) { *h = append(*h, x.(string)) }

func (h *numbers) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
