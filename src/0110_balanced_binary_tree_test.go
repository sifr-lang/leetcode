package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isBalanced(&TreeNode{3, &TreeNode{Val: 9}, &TreeNode{20, &TreeNode{Val: 15}, &TreeNode{Val: 7}}}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		isBalanced(&TreeNode{
			1,
			&TreeNode{2, &TreeNode{3, &TreeNode{Val: 4}, &TreeNode{Val: 4}}, &TreeNode{Val: 3}},
			&TreeNode{Val: 2},
		}),
		false,
	)
}

func TestExample3(t *testing.T) {
	checkEqual(t, isBalanced(nil), true)
}
