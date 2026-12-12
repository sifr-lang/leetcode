package main

func hasAllCodes(s string, k int) bool {
	seen := map[string]bool{}
	for i := 0; i+k <= len(s); i++ {
		seen[s[i:i+k]] = true
	}
	return len(seen) == 1<<k
}
