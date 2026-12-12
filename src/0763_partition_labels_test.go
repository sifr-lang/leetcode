package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, partitionLabels("ababcbacadefegdehijhklij"), []int{9, 7, 8})
}
