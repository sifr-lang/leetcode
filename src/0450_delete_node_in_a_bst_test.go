package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		treeText(deleteNode(
			&TreeNode{5, &TreeNode{3, &TreeNode{Val: 2}, &TreeNode{Val: 4}}, &TreeNode{6, nil, &TreeNode{Val: 7}}},
			3,
		)),
		treeText(&TreeNode{5, &TreeNode{4, &TreeNode{Val: 2}, nil}, &TreeNode{6, nil, &TreeNode{Val: 7}}}),
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		treeText(deleteNode(
			&TreeNode{5, &TreeNode{3, &TreeNode{Val: 2}, &TreeNode{Val: 4}}, &TreeNode{6, nil, &TreeNode{Val: 7}}},
			0,
		)),
		treeText(&TreeNode{5, &TreeNode{3, &TreeNode{Val: 2}, &TreeNode{Val: 4}}, &TreeNode{6, nil, &TreeNode{Val: 7}}}),
	)
}

func TestExample3(t *testing.T) {
	checkEqual(t, deleteNode(nil, 0), nil)
}
