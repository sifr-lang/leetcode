package main

func bestClosingTime(customers string) int {
	penalty, best := 0, 0
	for i, c := range customers {
		if c == 'Y' {
			penalty--
			if penalty < 0 {
				best = i + 1
				penalty = 0
			}
		} else {
			penalty++
		}
	}
	return best
}
