package main

import "testing"

func TestExample1(t *testing.T) {
	set := Constructor()
	checkEqual(t, set.Insert(1), true)
}

func TestExample2(t *testing.T) {
	set := Constructor()
	set.Insert(1)
	checkEqual(t, set.Remove(2), false)
}

func TestExample3(t *testing.T) {
	set := Constructor()
	set.Insert(1)
	set.Remove(2)
	checkEqual(t, set.Insert(2), true)
}

func TestExample4(t *testing.T) {
	set := Constructor()
	set.Insert(1)
	set.Remove(2)
	set.Insert(2)
	checkEqual(t, set.GetRandom(), 1)
}

func TestExample5(t *testing.T) {
	set := Constructor()
	set.Insert(1)
	set.Remove(2)
	set.Insert(2)
	set.GetRandom()
	checkEqual(t, set.Remove(1), true)
}

func TestExample6(t *testing.T) {
	set := Constructor()
	set.Insert(1)
	set.Remove(2)
	set.Insert(2)
	set.GetRandom()
	set.Remove(1)
	checkEqual(t, set.Insert(2), false)
}

func TestExample7(t *testing.T) {
	set := Constructor()
	set.Insert(1)
	set.Remove(2)
	set.Insert(2)
	set.GetRandom()
	set.Remove(1)
	set.Insert(2)
	checkEqual(t, set.GetRandom(), 2)
}
