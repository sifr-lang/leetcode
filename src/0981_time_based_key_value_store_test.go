package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.Set("foo", "bar", 1)
	checkEqual(t, obj.Get("foo", 1), "bar")
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.Set("foo", "bar", 1)
	obj.Get("foo", 1)
	checkEqual(t, obj.Get("foo", 3), "bar")
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.Set("foo", "bar", 1)
	obj.Get("foo", 1)
	obj.Get("foo", 3)
	obj.Set("foo", "bar2", 4)
	checkEqual(t, obj.Get("foo", 4), "bar2")
}

func TestExample4(t *testing.T) {
	obj := Constructor()
	obj.Set("foo", "bar", 1)
	obj.Get("foo", 1)
	obj.Get("foo", 3)
	obj.Set("foo", "bar2", 4)
	obj.Get("foo", 4)
	checkEqual(t, obj.Get("foo", 5), "bar2")
}
