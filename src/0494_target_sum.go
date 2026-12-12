package main

func findTargetSumWays(nums []int, target int) int {
	memo := map[[2]int]int{}
	var ways func(int, int) int
	ways = func(i, sum int) int {
		if i == len(nums) {
			if sum == target {
				return 1
			}
			return 0
		}
		key := [2]int{i, sum}
		if count, ok := memo[key]; ok {
			return count
		}
		memo[key] = ways(i+1, sum+nums[i]) + ways(i+1, sum-nums[i])
		return memo[key]
	}
	return ways(0, 0)
}
