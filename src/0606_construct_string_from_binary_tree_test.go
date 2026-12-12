package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, tree2str(&TreeNode{1, &TreeNode{2, &TreeNode{Val: 4}, nil}, &TreeNode{Val: 3}}), "1(2(4))(3)")
}

func TestExample2(t *testing.T) {
	checkEqual(t, tree2str(&TreeNode{1, &TreeNode{2, nil, &TreeNode{Val: 4}}, &TreeNode{Val: 3}}), "1(2()(4))(3)")
}
