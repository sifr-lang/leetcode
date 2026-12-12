package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	checkEqual(t, obj.Next(100), 1)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.Next(100)
	checkEqual(t, obj.Next(80), 1)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.Next(100)
	obj.Next(80)
	checkEqual(t, obj.Next(60), 1)
}

func TestExample4(t *testing.T) {
	obj := Constructor()
	obj.Next(100)
	obj.Next(80)
	obj.Next(60)
	checkEqual(t, obj.Next(70), 2)
}

func TestExample5(t *testing.T) {
	obj := Constructor()
	obj.Next(100)
	obj.Next(80)
	obj.Next(60)
	obj.Next(70)
	checkEqual(t, obj.Next(60), 1)
}

func TestExample6(t *testing.T) {
	obj := Constructor()
	obj.Next(100)
	obj.Next(80)
	obj.Next(60)
	obj.Next(70)
	obj.Next(60)
	checkEqual(t, obj.Next(75), 4)
}

func TestExample7(t *testing.T) {
	obj := Constructor()
	obj.Next(100)
	obj.Next(80)
	obj.Next(60)
	obj.Next(70)
	obj.Next(60)
	obj.Next(75)
	checkEqual(t, obj.Next(85), 6)
}
