package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.Push(1)
	obj.Push(2)
	checkEqual(t, obj.Peek(), 1)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.Push(1)
	obj.Push(2)
	obj.Peek()
	checkEqual(t, obj.Pop(), 1)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.Push(1)
	obj.Push(2)
	obj.Peek()
	obj.Pop()
	checkEqual(t, obj.Empty(), false)
}
