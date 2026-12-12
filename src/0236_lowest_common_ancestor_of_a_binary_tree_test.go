package main

import "testing"

func TestExample1(t *testing.T) {
	root := &TreeNode{
		3,
		&TreeNode{5, &TreeNode{Val: 6}, &TreeNode{2, &TreeNode{Val: 7}, &TreeNode{Val: 4}}},
		&TreeNode{1, &TreeNode{Val: 0}, &TreeNode{Val: 8}},
	}
	checkEqual(t, treeText(lowestCommonAncestor(root, root.Left, root.Right)), treeText(root))
}

func TestExample2(t *testing.T) {
	root := &TreeNode{
		3,
		&TreeNode{5, &TreeNode{Val: 6}, &TreeNode{2, &TreeNode{Val: 7}, &TreeNode{Val: 4}}},
		&TreeNode{1, &TreeNode{Val: 0}, &TreeNode{Val: 8}},
	}
	checkEqual(t, treeText(lowestCommonAncestor(root, root.Left, root.Left.Right.Right)), treeText(root.Left))
}

func TestExample3(t *testing.T) {
	root2 := &TreeNode{1, &TreeNode{Val: 2}, nil}
	checkEqual(t, treeText(lowestCommonAncestor(root2, root2, root2.Left)), treeText(root2))
}
