package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, longestCommonPrefix([]string{"flower", "flow", "flight"}), "fl")
}

func TestExample2(t *testing.T) {
	checkEqual(t, longestCommonPrefix([]string{"dog", "racecar", "car"}), "")
}

func TestExample3(t *testing.T) {
	checkEqual(t, longestCommonPrefix([]string{"interspecies", "interstellar", "interstate"}), "inters")
}

func TestExample4(t *testing.T) {
	checkEqual(t, longestCommonPrefix([]string{"a"}), "a")
}
