package main

func asteroidCollision(asteroids []int) []int {
	var stack []int
	for _, x := range asteroids {
		for len(stack) > 0 && x < 0 && stack[len(stack)-1] > 0 {
			top := stack[len(stack)-1]
			if top <= -x {
				stack = stack[:len(stack)-1]
			}
			if top >= -x {
				x = 0
			}
		}
		if x != 0 {
			stack = append(stack, x)
		}
	}
	return stack
}
