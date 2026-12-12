package main

func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	shortest := len(strs[0])
	for _, s := range strs[1:] {
		shortest = min(shortest, len(s))
	}
	for i := range shortest {
		for _, s := range strs[1:] {
			if s[i] != strs[0][i] {
				return strs[0][:i]
			}
		}
	}
	return strs[0][:shortest]
}
