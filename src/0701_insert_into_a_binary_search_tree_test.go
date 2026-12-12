package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		treeText(insertIntoBST(&TreeNode{4, &TreeNode{2, &TreeNode{Val: 1}, &TreeNode{Val: 3}}, &TreeNode{Val: 7}}, 5)),
		treeText(&TreeNode{4, &TreeNode{2, &TreeNode{Val: 1}, &TreeNode{Val: 3}}, &TreeNode{7, &TreeNode{Val: 5}, nil}}),
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		treeText(insertIntoBST(
			&TreeNode{40, &TreeNode{20, &TreeNode{Val: 10}, &TreeNode{Val: 30}}, &TreeNode{60, &TreeNode{Val: 50}, &TreeNode{Val: 70}}},
			25,
		)),
		treeText(&TreeNode{
			40,
			&TreeNode{20, &TreeNode{Val: 10}, &TreeNode{30, &TreeNode{Val: 25}, nil}},
			&TreeNode{60, &TreeNode{Val: 50}, &TreeNode{Val: 70}},
		}),
	)
}

func TestExample3(t *testing.T) {
	checkEqual(t,
		treeText(insertIntoBST(&TreeNode{4, &TreeNode{2, &TreeNode{Val: 1}, &TreeNode{Val: 3}}, &TreeNode{Val: 7}}, 5)),
		treeText(&TreeNode{4, &TreeNode{2, &TreeNode{Val: 1}, &TreeNode{Val: 3}}, &TreeNode{7, &TreeNode{Val: 5}, nil}}),
	)
}
