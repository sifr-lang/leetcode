package main

import "testing"

func TestExample1(t *testing.T) {
	root := &TreeNode{
		6,
		&TreeNode{2, &TreeNode{Val: 0}, &TreeNode{4, &TreeNode{Val: 3}, &TreeNode{Val: 5}}},
		&TreeNode{8, &TreeNode{Val: 7}, &TreeNode{Val: 9}},
	}
	checkEqual(t, treeText(lowestCommonAncestor(root, root.Left, root.Right)), treeText(root))
}

func TestExample2(t *testing.T) {
	root := &TreeNode{
		6,
		&TreeNode{2, &TreeNode{Val: 0}, &TreeNode{4, &TreeNode{Val: 3}, &TreeNode{Val: 5}}},
		&TreeNode{8, &TreeNode{Val: 7}, &TreeNode{Val: 9}},
	}
	checkEqual(t, treeText(lowestCommonAncestor(root, root.Left, root.Left.Right)), treeText(root.Left))
}

func TestExample3(t *testing.T) {
	checkEqual(t,
		treeText(lowestCommonAncestor(&TreeNode{2, &TreeNode{Val: 1}, nil}, &TreeNode{Val: 2}, &TreeNode{Val: 1})),
		treeText(&TreeNode{2, &TreeNode{Val: 1}, nil}),
	)
}
