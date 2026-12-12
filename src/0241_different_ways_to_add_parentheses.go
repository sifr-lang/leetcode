package main

import "strconv"

func diffWaysToCompute(expression string) []int {
	var result []int
	for i, op := range expression {
		if op != '+' && op != '-' && op != '*' {
			continue
		}
		left, right := diffWaysToCompute(expression[:i]), diffWaysToCompute(expression[i+1:])
		for _, a := range left {
			for _, b := range right {
				switch op {
				case '+':
					result = append(result, a+b)
				case '-':
					result = append(result, a-b)
				case '*':
					result = append(result, a*b)
				}
			}
		}
	}
	if len(result) == 0 {
		v, err := strconv.Atoi(expression)
		if err != nil {
			panic(err)
		}
		return []int{v}
	}
	return result
}
