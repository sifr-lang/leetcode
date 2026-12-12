package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, treeText(sortedArrayToBST([]int{-10, -3, 0, 5, 9})), "0(-3(-10(None,None),None),9(5(None,None),None))")
}

func TestExample2(t *testing.T) {
	checkEqual(t, treeText(sortedArrayToBST([]int{1, 3})), "3(1(None,None),None)")
}
