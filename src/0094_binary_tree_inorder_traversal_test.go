package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, inorderTraversal(&TreeNode{1, nil, &TreeNode{2, &TreeNode{Val: 3}, nil}}), []int{1, 3, 2})
}

func TestExample2(t *testing.T) {
	checkSlice(t,
		inorderTraversal(&TreeNode{
			1,
			&TreeNode{2, &TreeNode{Val: 4}, &TreeNode{5, &TreeNode{Val: 6}, &TreeNode{Val: 7}}},
			&TreeNode{3, nil, &TreeNode{8, &TreeNode{Val: 9}, nil}},
		}),
		[]int{4, 2, 6, 5, 7, 1, 3, 9, 8},
	)
}

func TestExample3(t *testing.T) {
	checkSlice(t, inorderTraversal(nil), []int{})
}
