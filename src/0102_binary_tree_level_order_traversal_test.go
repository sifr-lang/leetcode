package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t,
		levelOrder(&TreeNode{3, &TreeNode{Val: 9}, &TreeNode{20, &TreeNode{Val: 15}, &TreeNode{Val: 7}}}),
		[][]int{{3}, {9, 20}, {15, 7}},
	)
}

func TestExample2(t *testing.T) {
	checkRows(t, levelOrder(&TreeNode{Val: 1}), [][]int{{1}})
}

func TestExample3(t *testing.T) {
	checkRows(t, levelOrder(nil), [][]int{})
}
