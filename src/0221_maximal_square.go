package main

func maximalSquare(matrix [][]byte) int {
	if len(matrix) == 0 {
		return 0
	}
	prev := make([]int, len(matrix[0])+1)
	best := 0
	for _, row := range matrix {
		dp := make([]int, len(prev))
		for j, c := range row {
			if c == '1' {
				dp[j+1] = 1 + min(prev[j], prev[j+1], dp[j])
				best = max(best, dp[j+1])
			}
		}
		prev = dp
	}
	return best * best
}
