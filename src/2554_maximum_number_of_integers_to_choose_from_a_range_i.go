package main

func maxCount(banned []int, n, maxSum int) int {
	allowed := make(map[int]bool, n)
	for i := 1; i <= n; i++ {
		allowed[i] = true
	}
	for _, x := range banned {
		delete(allowed, x)
	}
	total, count := 0, 0
	for i := 1; i <= n; i++ {
		if !allowed[i] {
			continue
		}
		total += i
		if total > maxSum {
			break
		}
		count++
	}
	return count
}
