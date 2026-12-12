package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t,
		rightSideView(&TreeNode{1, &TreeNode{2, nil, &TreeNode{Val: 5}}, &TreeNode{3, nil, &TreeNode{Val: 4}}}),
		[]int{1, 3, 4},
	)
}

func TestExample2(t *testing.T) {
	checkSlice(t,
		rightSideView(&TreeNode{1, &TreeNode{2, &TreeNode{4, &TreeNode{Val: 5}, nil}, nil}, &TreeNode{Val: 3}}),
		[]int{1, 3, 4, 5},
	)
}

func TestExample3(t *testing.T) {
	checkSlice(t, rightSideView(&TreeNode{1, nil, &TreeNode{Val: 3}}), []int{1, 3})
}
