package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		treeText(trimBST(&TreeNode{1, &TreeNode{Val: 0}, &TreeNode{Val: 2}}, 1, 2)),
		treeText(&TreeNode{1, nil, &TreeNode{Val: 2}}),
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		treeText(trimBST(&TreeNode{3, &TreeNode{0, nil, &TreeNode{2, &TreeNode{Val: 1}, nil}}, &TreeNode{Val: 4}}, 1, 3)),
		treeText(&TreeNode{3, &TreeNode{2, &TreeNode{Val: 1}, nil}, nil}),
	)
}
