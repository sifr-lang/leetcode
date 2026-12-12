package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.Push(-2)
	obj.Push(0)
	obj.Push(-3)
	checkEqual(t, obj.GetMin(), -3)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.Push(-2)
	obj.Push(0)
	obj.Push(-3)
	obj.GetMin()
	obj.Pop()
	checkEqual(t, obj.Top(), 0)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.Push(-2)
	obj.Push(0)
	obj.Push(-3)
	obj.GetMin()
	obj.Pop()
	obj.Top()
	checkEqual(t, obj.GetMin(), -2)
}
