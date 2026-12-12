package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.Push(1)
	obj.Push(2)
	checkEqual(t, obj.Top(), 2)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.Push(1)
	obj.Push(2)
	obj.Top()
	checkEqual(t, obj.Pop(), 2)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.Push(1)
	obj.Push(2)
	obj.Top()
	obj.Pop()
	checkEqual(t, obj.Empty(), false)
}
