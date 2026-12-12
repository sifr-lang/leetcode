package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.Put(1, 1)
	obj.Put(2, 2)
	checkEqual(t, obj.Get(1), 1)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.Put(1, 1)
	obj.Put(2, 2)
	obj.Get(1)
	checkEqual(t, obj.Get(3), -1)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.Put(1, 1)
	obj.Put(2, 2)
	obj.Get(1)
	obj.Get(3)
	obj.Put(2, 1)
	checkEqual(t, obj.Get(2), 1)
}

func TestExample4(t *testing.T) {
	obj := Constructor()
	obj.Put(1, 1)
	obj.Put(2, 2)
	obj.Get(1)
	obj.Get(3)
	obj.Put(2, 1)
	obj.Get(2)
	obj.Remove(2)
	checkEqual(t, obj.Get(2), -1)
}

func TestExample5(t *testing.T) {
	obj := Constructor()
	obj.Put(1, 1)
	obj.Put(2, 2)
	obj.Get(1)
	obj.Get(3)
	obj.Put(2, 1)
	obj.Get(2)
	obj.Remove(2)
	obj.Get(2)
	obj.Put(5, -1)
	checkEqual(t, obj.Get(5), -1)
}

func TestExample6(t *testing.T) {
	obj := Constructor()
	obj.Put(1, 1)
	obj.Put(2, 2)
	obj.Get(1)
	obj.Get(3)
	obj.Put(2, 1)
	obj.Get(2)
	obj.Remove(2)
	obj.Get(2)
	obj.Put(5, -1)
	obj.Get(5)
	obj.Put(5, 7)
	checkEqual(t, obj.Get(5), 7)
}

func TestExample7(t *testing.T) {
	obj := Constructor()
	obj.Put(1, 1)
	obj.Put(2, 2)
	obj.Get(1)
	obj.Get(3)
	obj.Put(2, 1)
	obj.Get(2)
	obj.Remove(2)
	obj.Get(2)
	obj.Put(5, -1)
	obj.Get(5)
	obj.Put(5, 7)
	obj.Get(5)
	obj.Remove(5)
	checkEqual(t, obj.Get(5), -1)
}
