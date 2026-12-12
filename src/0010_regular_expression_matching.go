package main

func isMatch(s, p string) bool {
	memo := map[[2]int]bool{}
	var match func(int, int) bool
	match = func(i, j int) bool {
		if j == len(p) {
			return i == len(s)
		}
		key := [2]int{i, j}
		if result, ok := memo[key]; ok {
			return result
		}
		first := i < len(s) && (p[j] == '.' || s[i] == p[j])
		if j+1 < len(p) && p[j+1] == '*' {
			memo[key] = match(i, j+2) || first && match(i+1, j)
		} else {
			memo[key] = first && match(i+1, j+1)
		}
		return memo[key]
	}
	return match(0, 0)
}
