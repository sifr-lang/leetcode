package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.AddAtHead(1)
	obj.AddAtTail(3)
	obj.AddAtIndex(1, 2)
	checkEqual(t, obj.Get(1), 2)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.AddAtHead(1)
	obj.AddAtTail(3)
	obj.AddAtIndex(1, 2)
	obj.Get(1)
	obj.DeleteAtIndex(1)
	checkEqual(t, obj.Get(1), 3)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.AddAtHead(1)
	obj.AddAtTail(3)
	obj.AddAtIndex(1, 2)
	obj.Get(1)
	obj.DeleteAtIndex(1)
	obj.Get(1)
	obj.AddAtIndex(3, 4)
	checkEqual(t, obj.Get(3), -1)
}

func TestExample4(t *testing.T) {
	obj := Constructor()
	obj.AddAtHead(1)
	obj.AddAtTail(3)
	obj.AddAtIndex(1, 2)
	obj.Get(1)
	obj.DeleteAtIndex(1)
	obj.Get(1)
	obj.AddAtIndex(3, 4)
	obj.Get(3)
	obj.AddAtIndex(-1, 5)
	checkEqual(t, obj.Get(0), 5)
}

func TestExample5(t *testing.T) {
	obj := Constructor()
	obj.AddAtHead(1)
	obj.AddAtTail(3)
	obj.AddAtIndex(1, 2)
	obj.Get(1)
	obj.DeleteAtIndex(1)
	obj.Get(1)
	obj.AddAtIndex(3, 4)
	obj.Get(3)
	obj.AddAtIndex(-1, 5)
	obj.Get(0)
	obj.DeleteAtIndex(0)
	checkEqual(t, obj.Get(0), 1)
}
