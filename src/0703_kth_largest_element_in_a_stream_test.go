package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor(3, []int{4, 5, 8, 2})
	checkEqual(t, obj.Add(3), 4)
}

func TestExample2(t *testing.T) {
	obj := Constructor(3, []int{4, 5, 8, 2})
	obj.Add(3)
	checkEqual(t, obj.Add(5), 5)
}

func TestExample3(t *testing.T) {
	obj := Constructor(3, []int{4, 5, 8, 2})
	obj.Add(3)
	obj.Add(5)
	checkEqual(t, obj.Add(10), 5)
}

func TestExample4(t *testing.T) {
	obj := Constructor(3, []int{4, 5, 8, 2})
	obj.Add(3)
	obj.Add(5)
	obj.Add(10)
	checkEqual(t, obj.Add(9), 8)
}

func TestExample5(t *testing.T) {
	obj := Constructor(3, []int{4, 5, 8, 2})
	obj.Add(3)
	obj.Add(5)
	obj.Add(10)
	obj.Add(9)
	checkEqual(t, obj.Add(4), 8)
}
