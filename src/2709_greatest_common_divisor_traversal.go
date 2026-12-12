package main

func canTraverseAllPairs(nums []int) bool {
	parent, size := make([]int, len(nums)), make([]int, len(nums))
	for i := range nums {
		parent[i], size[i] = i, 1
	}
	var find func(int) int
	find = func(x int) int {
		if x != parent[x] {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	components := len(nums)
	owner := map[int]int{}
	connect := func(i, factor int) {
		j, ok := owner[factor]
		if !ok {
			owner[factor] = i
			return
		}
		a, b := find(i), find(j)
		if a == b {
			return
		}
		if size[a] < size[b] {
			a, b = b, a
		}
		parent[b] = a
		size[a] += size[b]
		components--
	}
	for i, n := range nums {
		for f := 2; f*f <= n; f++ {
			if n%f == 0 {
				connect(i, f)
				for n%f == 0 {
					n /= f
				}
			}
		}
		if n > 1 {
			connect(i, n)
		}
	}
	return components == 1
}
