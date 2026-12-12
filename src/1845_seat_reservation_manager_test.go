package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor(5)
	checkEqual(t, obj.Reserve(), 1)
}

func TestExample2(t *testing.T) {
	obj := Constructor(5)
	obj.Reserve()
	checkEqual(t, obj.Reserve(), 2)
}

func TestExample3(t *testing.T) {
	obj := Constructor(5)
	obj.Reserve()
	obj.Reserve()
	obj.Unreserve(2)
	checkEqual(t, obj.Reserve(), 2)
}

func TestExample4(t *testing.T) {
	obj := Constructor(5)
	obj.Reserve()
	obj.Reserve()
	obj.Unreserve(2)
	obj.Reserve()
	checkEqual(t, obj.Reserve(), 3)
}

func TestExample5(t *testing.T) {
	obj := Constructor(5)
	obj.Reserve()
	obj.Reserve()
	obj.Unreserve(2)
	obj.Reserve()
	obj.Reserve()
	checkEqual(t, obj.Reserve(), 4)
}

func TestExample6(t *testing.T) {
	obj := Constructor(5)
	obj.Reserve()
	obj.Reserve()
	obj.Unreserve(2)
	obj.Reserve()
	obj.Reserve()
	obj.Reserve()
	checkEqual(t, obj.Reserve(), 5)
}
