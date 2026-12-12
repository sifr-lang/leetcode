package main

func interchangeableRectangles(rectangles [][]int) int {
	counts := map[[2]int]int{}
	for _, r := range rectangles {
		a, b := r[0], r[1]
		for b != 0 {
			a, b = b, a%b
		}
		counts[[2]int{r[0] / a, r[1] / a}]++
	}
	pairs := 0
	for _, n := range counts {
		pairs += n * (n - 1) / 2
	}
	return pairs
}
