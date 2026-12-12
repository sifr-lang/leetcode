package main

func allPossibleFBT(n int) []*TreeNode {
	memo := map[int][]*TreeNode{0: nil, 1: {{}}}
	var trees func(int) []*TreeNode
	trees = func(size int) []*TreeNode {
		if cached, ok := memo[size]; ok {
			return cached
		}
		var result []*TreeNode
		for i := range size {
			left, right := trees(i), trees(size-1-i)
			for _, a := range left {
				for _, b := range right {
					result = append(result, &TreeNode{Left: a, Right: b})
				}
			}
		}
		memo[size] = result
		return result
	}
	return trees(n)
}
