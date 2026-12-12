package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor(1, 1, 0)
	checkEqual(t, obj.AddCar(1), true)
}

func TestExample2(t *testing.T) {
	obj := Constructor(1, 1, 0)
	obj.AddCar(1)
	checkEqual(t, obj.AddCar(2), true)
}

func TestExample3(t *testing.T) {
	obj := Constructor(1, 1, 0)
	obj.AddCar(1)
	obj.AddCar(2)
	checkEqual(t, obj.AddCar(3), false)
}

func TestExample4(t *testing.T) {
	obj := Constructor(1, 1, 0)
	obj.AddCar(1)
	obj.AddCar(2)
	obj.AddCar(3)
	checkEqual(t, obj.AddCar(1), false)
}
