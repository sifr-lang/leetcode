package main

import "container/heap"

func leastInterval(tasks []byte, n int) int {
	counts := map[byte]int{}
	for _, c := range tasks {
		counts[c]++
	}
	var pending maxHeap
	for _, count := range counts {
		heap.Push(&pending, count)
	}
	type task struct{ left, ready int }
	var cooling []task
	time := 0
	for len(pending) > 0 || len(cooling) > 0 {
		time++
		if len(pending) == 0 {
			time = cooling[0].ready
		} else if left := heap.Pop(&pending).(int) - 1; left > 0 {
			cooling = append(cooling, task{left, time + n})
		}
		if len(cooling) > 0 && time == cooling[0].ready {
			heap.Push(&pending, cooling[0].left)
			cooling = cooling[1:]
		}
	}
	return time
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
