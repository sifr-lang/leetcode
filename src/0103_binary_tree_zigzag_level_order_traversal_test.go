package main

import "testing"

func TestExample1(t *testing.T) {
	checkRows(t,
		zigzagLevelOrder(&TreeNode{3, &TreeNode{Val: 9}, &TreeNode{20, &TreeNode{Val: 15}, &TreeNode{Val: 7}}}),
		[][]int{{3}, {20, 9}, {15, 7}},
	)
}

func TestExample2(t *testing.T) {
	checkRows(t, zigzagLevelOrder(&TreeNode{Val: 1}), [][]int{{1}})
}

func TestExample3(t *testing.T) {
	checkRows(t, zigzagLevelOrder(nil), [][]int{})
}
