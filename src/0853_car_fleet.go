package main

import (
	"cmp"
	"slices"
)

func carFleet(target int, position, speed []int) int {
	type car struct{ pos, speed int }
	cars := make([]car, len(position))
	for i, x := range position {
		cars[i] = car{x, speed[i]}
	}
	slices.SortFunc(cars, func(a, b car) int { return cmp.Compare(b.pos, a.pos) })
	var times []float64
	for _, c := range cars {
		arrival := float64(target-c.pos) / float64(c.speed)
		if len(times) == 0 || arrival > times[len(times)-1] {
			times = append(times, arrival)
		}
	}
	return len(times)
}
