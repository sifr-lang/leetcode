package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, pushDominoes("RR.L"), "RR.L")
}

func TestExample2(t *testing.T) {
	checkEqual(t, pushDominoes(".L.R...LR..L.."), "LL.RR.LLRRLL..")
}
