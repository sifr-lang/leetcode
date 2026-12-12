package main

import "strconv"

func splitString(s string) bool {
	var visit func(int, int64) bool
	visit = func(i int, prev int64) bool {
		if i == len(s) {
			return true
		}
		for j := i + 1; j <= len(s); j++ {
			v, err := strconv.ParseInt(s[i:j], 10, 64)
			if err != nil {
				break
			}
			if v == prev-1 && visit(j, v) {
				return true
			}
		}
		return false
	}
	for i := 1; i < len(s); i++ {
		first, err := strconv.ParseInt(s[:i], 10, 64)
		if err != nil {
			break
		}
		if visit(i, first) {
			return true
		}
	}
	return false
}
