package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.Push(5)
	obj.Push(7)
	obj.Push(5)
	obj.Push(7)
	obj.Push(4)
	obj.Push(5)
	checkEqual(t, obj.Pop(), 5)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.Push(5)
	obj.Push(7)
	obj.Push(5)
	obj.Push(7)
	obj.Push(4)
	obj.Push(5)
	obj.Pop()
	checkEqual(t, obj.Pop(), 7)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.Push(5)
	obj.Push(7)
	obj.Push(5)
	obj.Push(7)
	obj.Push(4)
	obj.Push(5)
	obj.Pop()
	obj.Pop()
	checkEqual(t, obj.Pop(), 5)
}

func TestExample4(t *testing.T) {
	obj := Constructor()
	obj.Push(5)
	obj.Push(7)
	obj.Push(5)
	obj.Push(7)
	obj.Push(4)
	obj.Push(5)
	obj.Pop()
	obj.Pop()
	obj.Pop()
	checkEqual(t, obj.Pop(), 4)
}
