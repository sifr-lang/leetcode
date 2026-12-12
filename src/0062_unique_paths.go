package main

func uniquePaths(m, n int) int {
	bottom := make([]int, n)
	for i := range bottom {
		bottom[i] = 1
	}
	for range m - 1 {
		row := make([]int, n)
		row[n-1] = 1
		for j := n - 2; j >= 0; j-- {
			row[j] = bottom[j] + row[j+1]
		}
		bottom = row
	}
	return bottom[0]
}
