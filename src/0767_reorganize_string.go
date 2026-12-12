package main

import (
	"container/heap"
	"strings"
)

func reorganizeString(s string) string {
	counts := map[rune]int{}
	for _, c := range s {
		counts[c]++
	}
	var pending letters
	for c, n := range counts {
		heap.Push(&pending, letter{c, n})
	}
	var previous letter
	var b strings.Builder
	for len(pending) > 0 {
		next := heap.Pop(&pending).(letter)
		b.WriteRune(next.char)
		if previous.count > 0 {
			heap.Push(&pending, previous)
		}
		next.count--
		previous = next
	}
	if previous.count > 0 {
		return ""
	}
	return b.String()
}

type letter struct {
	char  rune
	count int
}

type letters []letter

func (h letters) Len() int { return len(h) }

func (h letters) Less(i, j int) bool {
	return h[i].count > h[j].count || h[i].count == h[j].count && h[i].char < h[j].char
}

func (h letters) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *letters) Push(x any) { *h = append(*h, x.(letter)) }

func (h *letters) Pop() any {
	a := *h
	x := a[len(a)-1]
	*h = a[:len(a)-1]
	return x
}
