package main

import "strconv"

func calPoints(operations []string) int {
	var scores []int
	for _, op := range operations {
		n := len(scores)
		switch op {
		case "D":
			scores = append(scores, 2*scores[n-1])
		case "C":
			scores = scores[:n-1]
		case "+":
			scores = append(scores, scores[n-1]+scores[n-2])
		default:
			v, err := strconv.Atoi(op)
			if err != nil {
				panic(err)
			}
			scores = append(scores, v)
		}
	}
	total := 0
	for _, x := range scores {
		total += x
	}
	return total
}
