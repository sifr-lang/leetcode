package main

func buildTree(inorder, postorder []int) *TreeNode {
	index := make(map[int]int, len(inorder))
	for i, x := range inorder {
		index[x] = i
	}
	var build func(int, int) *TreeNode
	build = func(lo, hi int) *TreeNode {
		if lo >= hi {
			return nil
		}
		val := postorder[len(postorder)-1]
		postorder = postorder[:len(postorder)-1]
		mid := index[val]
		right := build(mid+1, hi)
		return &TreeNode{val, build(lo, mid), right}
	}
	return build(0, len(inorder))
}
