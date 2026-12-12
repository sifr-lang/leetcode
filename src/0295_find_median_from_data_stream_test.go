package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor()
	obj.AddNum(1)
	obj.AddNum(2)
	checkEqual(t, obj.FindMedian(), 1.5)
}

func TestExample2(t *testing.T) {
	obj := Constructor()
	obj.AddNum(1)
	obj.AddNum(2)
	obj.FindMedian()
	obj.AddNum(3)
	checkEqual(t, obj.FindMedian(), 2)
}
