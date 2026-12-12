package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		treeText(buildTree([]int{3, 9, 20, 15, 7}, []int{9, 3, 15, 20, 7})),
		"3(9(None,None),20(15(None,None),7(None,None)))",
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t, treeText(buildTree([]int{-1}, []int{-1})), "-1(None,None)")
}
