package main

func findNumberOfLIS(nums []int) int {
	type result struct{ length, count int }
	memo := map[int]result{}
	var best result
	var visit func(int) result
	visit = func(i int) result {
		if r, ok := memo[i]; ok {
			return r
		}
		r := result{1, 1}
		for j := i + 1; j < len(nums); j++ {
			if nums[j] <= nums[i] {
				continue
			}
			next := visit(j)
			if next.length+1 > r.length {
				r = result{next.length + 1, next.count}
			} else if next.length+1 == r.length {
				r.count += next.count
			}
		}
		if r.length > best.length {
			best = r
		} else if r.length == best.length {
			best.count += r.count
		}
		memo[i] = r
		return r
	}
	for i := range nums {
		visit(i)
	}
	return best.count
}
