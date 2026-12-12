package main

import (
	"container/heap"
	"slices"
)

func mostBooked(n int, meetings [][]int) int {
	slices.SortFunc(meetings, slices.Compare[[]int])
	var free roomIDs
	for i := range n {
		heap.Push(&free, i)
	}
	var busy bookings
	counts := make([]int, n)
	for _, meeting := range meetings {
		start, end := meeting[0], meeting[1]
		for len(busy) > 0 && busy[0].end <= start {
			heap.Push(&free, heap.Pop(&busy).(booking).room)
		}
		if len(free) == 0 {
			next := heap.Pop(&busy).(booking)
			end += next.end - start
			heap.Push(&free, next.room)
		}
		room := heap.Pop(&free).(int)
		counts[room]++
		heap.Push(&busy, booking{end, room})
	}
	return slices.Index(counts, slices.Max(counts))
}

type booking struct{ end, room int }

type roomIDs []int

func (h roomIDs) Len() int { return len(h) }

func (h roomIDs) Less(i, j int) bool { return h[i] < h[j] }

func (h roomIDs) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *roomIDs) Push(x any) { *h = append(*h, x.(int)) }

func (h *roomIDs) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}

type bookings []booking

func (h bookings) Len() int { return len(h) }

func (h bookings) Less(i, j int) bool {
	return h[i].end < h[j].end || h[i].end == h[j].end && h[i].room < h[j].room
}

func (h bookings) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *bookings) Push(x any) { *h = append(*h, x.(booking)) }

func (h *bookings) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
