package main

func partitionString(s string) int {
	count, seen := 1, 0
	for _, c := range s {
		mask := 1 << (c - 'a')
		if seen&mask != 0 {
			count++
			seen = 0
		}
		seen |= mask
	}
	return count
}
