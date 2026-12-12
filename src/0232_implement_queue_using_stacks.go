package main

import "slices"

type MyQueue struct{ in, out []int }

func Constructor() MyQueue { return MyQueue{} }

func (q *MyQueue) Push(x int) { q.in = append(q.in, x) }

func (q *MyQueue) Pop() int {
	v := q.Peek()
	q.out = q.out[:len(q.out)-1]
	return v
}

func (q *MyQueue) Peek() int {
	if len(q.out) == 0 {
		q.out, q.in = q.in, q.out
		slices.Reverse(q.out)
	}
	return q.out[len(q.out)-1]
}

func (q *MyQueue) Empty() bool { return len(q.in)+len(q.out) == 0 }
