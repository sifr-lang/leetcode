package main

func mergeTriplets(triplets [][]int, target []int) bool {
	good := map[int]bool{}
	for _, t := range triplets {
		if t[0] > target[0] || t[1] > target[1] || t[2] > target[2] {
			continue
		}
		for i, x := range t {
			if x == target[i] {
				good[i] = true
			}
		}
	}
	return len(good) == 3
}
