package main

import (
	"container/heap"
	"math"
	"slices"
)

func networkDelayTime(times [][]int, n, k int) int {
	graph := make([][]edge, n+1)
	for _, e := range times {
		graph[e[0]] = append(graph[e[0]], edge{e[1], e[2]})
	}
	dist := make([]int, n+1)
	for i := range dist {
		dist[i] = math.MaxInt
	}
	dist[k] = 0
	queue := paths{{k, 0}}
	for len(queue) > 0 {
		p := heap.Pop(&queue).(edge)
		if p.time > dist[p.node] {
			continue
		}
		for _, next := range graph[p.node] {
			if t := p.time + next.time; t < dist[next.node] {
				dist[next.node] = t
				heap.Push(&queue, edge{next.node, t})
			}
		}
	}
	answer := slices.Max(dist[1:])
	if answer == math.MaxInt {
		return -1
	}
	return answer
}

type edge struct{ node, time int }

type paths []edge

func (h paths) Len() int { return len(h) }

func (h paths) Less(i, j int) bool { return h[i].time < h[j].time }

func (h paths) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *paths) Push(x any) { *h = append(*h, x.(edge)) }

func (h *paths) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
