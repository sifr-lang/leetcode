package main

func lastStoneWeightII(stones []int) int {
	sum := 0
	for _, w := range stones {
		sum += w
	}
	memo := map[[2]int]int{}
	var solve func(int, int) int
	solve = func(i, total int) int {
		if total >= (sum+1)/2 || i == len(stones) {
			return max(2*total-sum, sum-2*total)
		}
		key := [2]int{i, total}
		if v, ok := memo[key]; ok {
			return v
		}
		memo[key] = min(solve(i+1, total), solve(i+1, total+stones[i]))
		return memo[key]
	}
	return solve(0, 0)
}
