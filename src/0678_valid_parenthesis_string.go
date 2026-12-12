package main

func checkValidString(s string) bool {
	low, high := 0, 0
	for _, c := range s {
		switch c {
		case '(':
			low++
			high++
		case ')':
			low--
			high--
		case '*':
			low--
			high++
		}
		if high < 0 {
			return false
		}
		low = max(low, 0)
	}
	return low == 0
}
