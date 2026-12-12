package main

func minSwaps(s string) int {
	excess, peak := 0, 0
	for _, c := range s {
		if c == '[' {
			excess--
		} else {
			excess++
		}
		peak = max(peak, excess)
	}
	return (peak + 1) / 2
}
