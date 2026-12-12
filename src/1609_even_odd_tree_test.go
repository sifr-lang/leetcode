package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		isEvenOddTree(&TreeNode{
			1,
			&TreeNode{10, &TreeNode{3, &TreeNode{Val: 12}, &TreeNode{Val: 8}}, nil},
			&TreeNode{4, &TreeNode{7, &TreeNode{Val: 6}, nil}, &TreeNode{9, nil, &TreeNode{Val: 2}}},
		}),
		true,
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		isEvenOddTree(&TreeNode{5, &TreeNode{4, &TreeNode{Val: 3}, &TreeNode{Val: 3}}, &TreeNode{2, &TreeNode{Val: 7}, nil}}),
		false,
	)
}

func TestExample3(t *testing.T) {
	checkEqual(t,
		isEvenOddTree(&TreeNode{5, &TreeNode{9, &TreeNode{Val: 3}, &TreeNode{Val: 5}}, &TreeNode{1, &TreeNode{Val: 7}, nil}}),
		false,
	)
}
