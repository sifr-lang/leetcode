package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor(3)
	checkEqual(t, obj.EnQueue(1), true)
}

func TestExample2(t *testing.T) {
	obj := Constructor(3)
	obj.EnQueue(1)
	checkEqual(t, obj.EnQueue(2), true)
}

func TestExample3(t *testing.T) {
	obj := Constructor(3)
	obj.EnQueue(1)
	obj.EnQueue(2)
	checkEqual(t, obj.EnQueue(3), true)
}

func TestExample4(t *testing.T) {
	obj := Constructor(3)
	obj.EnQueue(1)
	obj.EnQueue(2)
	obj.EnQueue(3)
	checkEqual(t, obj.EnQueue(4), false)
}

func TestExample5(t *testing.T) {
	obj := Constructor(3)
	obj.EnQueue(1)
	obj.EnQueue(2)
	obj.EnQueue(3)
	obj.EnQueue(4)
	checkEqual(t, obj.Rear(), 3)
}

func TestExample6(t *testing.T) {
	obj := Constructor(3)
	obj.EnQueue(1)
	obj.EnQueue(2)
	obj.EnQueue(3)
	obj.EnQueue(4)
	obj.Rear()
	checkEqual(t, obj.IsFull(), true)
}

func TestExample7(t *testing.T) {
	obj := Constructor(3)
	obj.EnQueue(1)
	obj.EnQueue(2)
	obj.EnQueue(3)
	obj.EnQueue(4)
	obj.Rear()
	obj.IsFull()
	checkEqual(t, obj.DeQueue(), true)
}

func TestExample8(t *testing.T) {
	obj := Constructor(3)
	obj.EnQueue(1)
	obj.EnQueue(2)
	obj.EnQueue(3)
	obj.EnQueue(4)
	obj.Rear()
	obj.IsFull()
	obj.DeQueue()
	checkEqual(t, obj.EnQueue(4), true)
}

func TestExample9(t *testing.T) {
	obj := Constructor(3)
	obj.EnQueue(1)
	obj.EnQueue(2)
	obj.EnQueue(3)
	obj.EnQueue(4)
	obj.Rear()
	obj.IsFull()
	obj.DeQueue()
	obj.EnQueue(4)
	checkEqual(t, obj.Rear(), 4)
}
