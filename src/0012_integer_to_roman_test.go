package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, intToRoman(3749), "MMMDCCXLIX")
}

func TestExample2(t *testing.T) {
	checkEqual(t, intToRoman(58), "LVIII")
}

func TestExample3(t *testing.T) {
	checkEqual(t, intToRoman(1994), "MCMXCIV")
}
