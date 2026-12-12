package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.Add([]int{3, 10})
	obj.Add([]int{11, 2})
	obj.Add([]int{3, 2})
	checkEqual(t, obj.Count([]int{11, 10}), 1)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.Add([]int{3, 10})
	obj.Add([]int{11, 2})
	obj.Add([]int{3, 2})
	obj.Count([]int{11, 10})
	checkEqual(t, obj.Count([]int{14, 8}), 0)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.Add([]int{3, 10})
	obj.Add([]int{11, 2})
	obj.Add([]int{3, 2})
	obj.Count([]int{11, 10})
	obj.Count([]int{14, 8})
	obj.Add([]int{11, 2})
	checkEqual(t, obj.Count([]int{11, 10}), 2)
}
