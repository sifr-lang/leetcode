package main

import "strings"

func intToRoman(num int) string {
	var b strings.Builder
	for _, pair := range []struct {
		value  int
		symbol string
	}{{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"}, {100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"}, {10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"}} {
		b.WriteString(strings.Repeat(pair.symbol, num/pair.value))
		num %= pair.value
	}
	return b.String()
}
