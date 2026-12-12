package main

import (
	"slices"
	"testing"
)

func TestExample1(t *testing.T) {
	checkSlice(t,
		slices.Sorted(slices.Values(findWords(
			[][]byte{[]byte("oaan"), []byte("etae"), []byte("ihkr"), []byte("iflv")},
			[]string{"oath", "pea", "eat", "rain"},
		))),
		[]string{"eat", "oath"},
	)
}

func TestExample2(t *testing.T) {
	checkSlice(t, slices.Sorted(slices.Values(findWords([][]byte{[]byte("ab"), []byte("cd")}, []string{"abcb"}))), []string{})
}
