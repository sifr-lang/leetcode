package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		treeText(invertTree(&TreeNode{
			4,
			&TreeNode{2, &TreeNode{Val: 1}, &TreeNode{Val: 3}},
			&TreeNode{7, &TreeNode{Val: 6}, &TreeNode{Val: 9}},
		})),
		treeText(&TreeNode{
			4,
			&TreeNode{7, &TreeNode{Val: 9}, &TreeNode{Val: 6}},
			&TreeNode{2, &TreeNode{Val: 3}, &TreeNode{Val: 1}},
		}),
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		treeText(invertTree(&TreeNode{2, &TreeNode{Val: 1}, &TreeNode{Val: 3}})),
		treeText(&TreeNode{2, &TreeNode{Val: 3}, &TreeNode{Val: 1}}),
	)
}

func TestExample3(t *testing.T) {
	checkEqual(t, invertTree(nil), nil)
}
