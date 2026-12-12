package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.Add(1)
	obj.Add(2)
	checkEqual(t, obj.Contains(1), true)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.Add(1)
	obj.Add(2)
	obj.Contains(1)
	checkEqual(t, obj.Contains(3), false)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.Add(1)
	obj.Add(2)
	obj.Contains(1)
	obj.Contains(3)
	obj.Add(2)
	checkEqual(t, obj.Contains(2), true)
}

func TestExample4(t *testing.T) {
	obj := Constructor()
	obj.Add(1)
	obj.Add(2)
	obj.Contains(1)
	obj.Contains(3)
	obj.Add(2)
	obj.Contains(2)
	obj.Remove(2)
	checkEqual(t, obj.Contains(2), false)
}
