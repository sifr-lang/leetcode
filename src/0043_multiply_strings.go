package main

import "strings"

func multiply(a, b string) string {
	if a == "0" || b == "0" {
		return "0"
	}
	digits := make([]byte, len(a)+len(b))
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			x := (a[i]-'0')*(b[j]-'0') + digits[i+j+1]
			digits[i+j+1] = x % 10
			digits[i+j] += x / 10
		}
	}
	for i := range digits {
		digits[i] += '0'
	}
	return strings.TrimLeft(string(digits), "0")
}
