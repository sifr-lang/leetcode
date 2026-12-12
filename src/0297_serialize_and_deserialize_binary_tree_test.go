package main

import "testing"

func TestExample1(t *testing.T) {
	root := &TreeNode{1, &TreeNode{Val: 2}, &TreeNode{3, &TreeNode{Val: 4}, &TreeNode{Val: 5}}}
	codec := Constructor()
	checkEqual(t, treeText(codec.Deserialize(codec.Serialize(root))), treeText(root))
}

func TestExample2(t *testing.T) {
	var root *TreeNode
	codec := Constructor()
	checkEqual(t, treeText(codec.Deserialize(codec.Serialize(root))), treeText(root))
}
