package main

type MyCircularQueue struct {
	values     []int
	head, size int
}

func Constructor(k int) MyCircularQueue { return MyCircularQueue{values: make([]int, k)} }

func (q *MyCircularQueue) EnQueue(x int) bool {
	if q.IsFull() {
		return false
	}
	q.values[(q.head+q.size)%len(q.values)] = x
	q.size++
	return true
}

func (q *MyCircularQueue) DeQueue() bool {
	if q.IsEmpty() {
		return false
	}
	q.head = (q.head + 1) % len(q.values)
	q.size--
	return true
}

func (q *MyCircularQueue) Front() int {
	if q.IsEmpty() {
		return -1
	}
	return q.values[q.head]
}

func (q *MyCircularQueue) Rear() int {
	if q.IsEmpty() {
		return -1
	}
	return q.values[(q.head+q.size-1)%len(q.values)]
}

func (q *MyCircularQueue) IsEmpty() bool { return q.size == 0 }

func (q *MyCircularQueue) IsFull() bool { return q.size == len(q.values) }
