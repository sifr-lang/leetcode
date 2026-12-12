package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		treeText(mergeTrees(
			&TreeNode{1, &TreeNode{3, &TreeNode{Val: 5}, nil}, &TreeNode{Val: 2}},
			&TreeNode{2, &TreeNode{1, nil, &TreeNode{Val: 4}}, &TreeNode{3, nil, &TreeNode{Val: 7}}},
		)),
		"3(4(5(None,None),4(None,None)),5(None,7(None,None)))",
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t, treeText(mergeTrees(&TreeNode{Val: 1}, &TreeNode{1, &TreeNode{Val: 2}, nil})), "2(2(None,None),None)")
}
