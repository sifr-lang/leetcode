package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		widthOfBinaryTree(&TreeNode{1, &TreeNode{3, &TreeNode{Val: 5}, &TreeNode{Val: 3}}, &TreeNode{2, nil, &TreeNode{Val: 9}}}),
		4,
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		widthOfBinaryTree(&TreeNode{
			1,
			&TreeNode{3, &TreeNode{5, &TreeNode{Val: 6}, nil}, nil},
			&TreeNode{2, nil, &TreeNode{9, &TreeNode{Val: 7}, nil}},
		}),
		7,
	)
}

func TestExample3(t *testing.T) {
	checkEqual(t, widthOfBinaryTree(&TreeNode{1, &TreeNode{3, &TreeNode{Val: 5}, nil}, &TreeNode{Val: 2}}), 2)
}
