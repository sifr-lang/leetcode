package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, romanToInt("III"), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, romanToInt("LVIII"), 58)
}

func TestExample3(t *testing.T) {
	checkEqual(t, romanToInt("MCMXCIV"), 1994)
}
