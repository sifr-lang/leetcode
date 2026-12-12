package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor(2)
	obj.Put(1, 1)
	obj.Put(2, 2)
	checkEqual(t, obj.Get(1), 1)
}

func TestExample2(t *testing.T) {
	obj := Constructor(2)
	obj.Put(1, 1)
	obj.Put(2, 2)
	obj.Get(1)
	obj.Put(3, 3)
	checkEqual(t, obj.Get(2), -1)
}

func TestExample3(t *testing.T) {
	obj := Constructor(2)
	obj.Put(1, 1)
	obj.Put(2, 2)
	obj.Get(1)
	obj.Put(3, 3)
	obj.Get(2)
	obj.Put(4, 4)
	checkEqual(t, obj.Get(1), -1)
}

func TestExample4(t *testing.T) {
	obj := Constructor(2)
	obj.Put(1, 1)
	obj.Put(2, 2)
	obj.Get(1)
	obj.Put(3, 3)
	obj.Get(2)
	obj.Put(4, 4)
	obj.Get(1)
	checkEqual(t, obj.Get(3), 3)
}

func TestExample5(t *testing.T) {
	obj := Constructor(2)
	obj.Put(1, 1)
	obj.Put(2, 2)
	obj.Get(1)
	obj.Put(3, 3)
	obj.Get(2)
	obj.Put(4, 4)
	obj.Get(1)
	obj.Get(3)
	checkEqual(t, obj.Get(4), 4)
}

func TestExample6(t *testing.T) {
	obj2 := Constructor(1)
	obj2.Put(8, -1)
	checkEqual(t, obj2.Get(8), -1)
}

func TestExample7(t *testing.T) {
	obj2 := Constructor(1)
	obj2.Put(8, -1)
	obj2.Get(8)
	obj2.Put(9, 9)
	checkEqual(t, obj2.Get(8), -1)
}

func TestExample8(t *testing.T) {
	obj2 := Constructor(1)
	obj2.Put(8, -1)
	obj2.Get(8)
	obj2.Put(9, 9)
	obj2.Get(8)
	checkEqual(t, obj2.Get(9), 9)
}
