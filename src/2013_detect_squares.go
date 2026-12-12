package main

type DetectSquares struct {
	points [][2]int
	counts map[[2]int]int
}

func Constructor() DetectSquares { return DetectSquares{counts: map[[2]int]int{}} }

func (s *DetectSquares) Add(point []int) {
	p := [2]int(point)
	s.points = append(s.points, p)
	s.counts[p]++
}

func (s *DetectSquares) Count(point []int) int {
	x, y := point[0], point[1]
	total := 0
	for _, p := range s.points {
		dx, dy := x-p[0], y-p[1]
		if dx != 0 && (dx == dy || dx == -dy) {
			total += s.counts[[2]int{p[0], y}] * s.counts[[2]int{x, p[1]}]
		}
	}
	return total
}
