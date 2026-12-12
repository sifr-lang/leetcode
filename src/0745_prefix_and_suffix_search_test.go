package main

import "testing"

func TestExample1(t *testing.T) {
	obj := Constructor([]string{"apple"})
	checkEqual(t, obj.F("a", "e"), 0)
}
