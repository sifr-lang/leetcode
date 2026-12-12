package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.CheckIn(45, "Leyton", 3)
	obj.CheckIn(32, "Paradise", 8)
	obj.CheckIn(27, "Leyton", 10)
	obj.CheckOut(45, "Waterloo", 15)
	obj.CheckOut(27, "Waterloo", 20)
	obj.CheckOut(32, "Cambridge", 22)
	checkEqual(t, obj.GetAverageTime("Paradise", "Cambridge"), 14.0)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.CheckIn(45, "Leyton", 3)
	obj.CheckIn(32, "Paradise", 8)
	obj.CheckIn(27, "Leyton", 10)
	obj.CheckOut(45, "Waterloo", 15)
	obj.CheckOut(27, "Waterloo", 20)
	obj.CheckOut(32, "Cambridge", 22)
	obj.GetAverageTime("Paradise", "Cambridge")
	checkEqual(t, obj.GetAverageTime("Leyton", "Waterloo"), 11.0)
}

func TestExample3(t *testing.T) {
	obj := Constructor()
	obj.CheckIn(45, "Leyton", 3)
	obj.CheckIn(32, "Paradise", 8)
	obj.CheckIn(27, "Leyton", 10)
	obj.CheckOut(45, "Waterloo", 15)
	obj.CheckOut(27, "Waterloo", 20)
	obj.CheckOut(32, "Cambridge", 22)
	obj.GetAverageTime("Paradise", "Cambridge")
	obj.GetAverageTime("Leyton", "Waterloo")
	obj.CheckIn(10, "Leyton", 24)
	checkEqual(t, obj.GetAverageTime("Leyton", "Waterloo"), 11.0)
}

func TestExample4(t *testing.T) {
	obj := Constructor()
	obj.CheckIn(45, "Leyton", 3)
	obj.CheckIn(32, "Paradise", 8)
	obj.CheckIn(27, "Leyton", 10)
	obj.CheckOut(45, "Waterloo", 15)
	obj.CheckOut(27, "Waterloo", 20)
	obj.CheckOut(32, "Cambridge", 22)
	obj.GetAverageTime("Paradise", "Cambridge")
	obj.GetAverageTime("Leyton", "Waterloo")
	obj.CheckIn(10, "Leyton", 24)
	obj.GetAverageTime("Leyton", "Waterloo")
	obj.CheckOut(10, "Waterloo", 38)
	checkEqual(t, obj.GetAverageTime("Leyton", "Waterloo"), 12.0)
}
