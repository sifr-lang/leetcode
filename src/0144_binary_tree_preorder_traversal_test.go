package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t, preorderTraversal(&TreeNode{1, nil, &TreeNode{2, &TreeNode{Val: 3}, nil}}), []int{1, 2, 3})
}

func TestExample2(t *testing.T) {
	checkSlice(t,
		preorderTraversal(&TreeNode{
			1,
			&TreeNode{2, &TreeNode{Val: 4}, &TreeNode{5, &TreeNode{Val: 6}, &TreeNode{Val: 7}}},
			&TreeNode{3, nil, &TreeNode{8, &TreeNode{Val: 9}, nil}},
		}),
		[]int{1, 2, 4, 5, 6, 7, 3, 8, 9},
	)
}

func TestExample3(t *testing.T) {
	checkSlice(t, preorderTraversal(nil), []int{})
}
