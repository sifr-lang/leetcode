package main

import (
	"slices"
	"testing"
)

func TestExample1(t *testing.T) {
	checkSlice(t,
		slices.Sorted(slices.Values(findRepeatedDnaSequences("AAAAACCCCCAAAAACCCCCCAAAAAGGGTTT"))),
		[]string{"AAAAACCCCC", "CCCCCAAAAA"},
	)
}

func TestExample2(t *testing.T) {
	checkSlice(t, slices.Sorted(slices.Values(findRepeatedDnaSequences("AAAAAAAAAAAAA"))), []string{"AAAAAAAAAA"})
}
