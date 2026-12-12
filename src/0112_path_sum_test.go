package main

import "testing"

func TestExample1(t *testing.T) {
	root := &TreeNode{
		5,
		&TreeNode{4, &TreeNode{11, &TreeNode{Val: 7}, &TreeNode{Val: 2}}, nil},
		&TreeNode{8, &TreeNode{Val: 13}, &TreeNode{4, nil, &TreeNode{Val: 1}}},
	}
	checkEqual(t, hasPathSum(root, 22), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, hasPathSum(&TreeNode{1, &TreeNode{Val: 2}, &TreeNode{Val: 3}}, 5), false)
}

func TestExample3(t *testing.T) {
	checkEqual(t, hasPathSum(nil, 0), false)
}
