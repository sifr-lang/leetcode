package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t,
		groupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"}),
		[][]string{{"eat", "tea", "ate"}, {"tan", "nat"}, {"bat"}},
	)
}

func TestExample2(t *testing.T) {
	checkRows(t, groupAnagrams([]string{""}), [][]string{{""}})
}

func TestExample3(t *testing.T) {
	checkRows(t, groupAnagrams([]string{"a"}), [][]string{{"a"}})
}
