package main

func findJudge(n int, trust [][]int) int {
	delta := map[int]int{}
	for _, e := range trust {
		delta[e[0]]--
		delta[e[1]]++
	}
	for i := 1; i <= n; i++ {
		if delta[i] == n-1 {
			return i
		}
	}
	return -1
}
