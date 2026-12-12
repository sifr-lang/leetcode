package main

import "container/heap"

func maxProbability(n int, edges [][]int, succProb []float64, start, end int) float64 {
	graph := make([][]path, n)
	for i, e := range edges {
		a, b := e[0], e[1]
		graph[a] = append(graph[a], path{b, succProb[i]})
		graph[b] = append(graph[b], path{a, succProb[i]})
	}
	best := make([]float64, n)
	best[start] = 1
	queue := paths{{start, 1}}
	for len(queue) > 0 {
		p := heap.Pop(&queue).(path)
		if p.node == end {
			return p.prob
		}
		if p.prob < best[p.node] {
			continue
		}
		for _, e := range graph[p.node] {
			if prob := e.prob * p.prob; prob > best[e.node] {
				best[e.node] = prob
				heap.Push(&queue, path{e.node, prob})
			}
		}
	}
	return 0
}

type path struct {
	node int
	prob float64
}

type paths []path

func (h paths) Len() int { return len(h) }

func (h paths) Less(i, j int) bool { return h[i].prob > h[j].prob }

func (h paths) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *paths) Push(x any) { *h = append(*h, x.(path)) }

func (h *paths) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
