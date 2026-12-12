package main

import (
	"slices"
	"strconv"
	"strings"
)

func largestNumber(nums []int) string {
	parts := make([]string, len(nums))
	for i, x := range nums {
		parts[i] = strconv.Itoa(x)
	}
	slices.SortFunc(parts, func(a, b string) int { return strings.Compare(b+a, a+b) })
	if parts[0] == "0" {
		return "0"
	}
	return strings.Join(parts, "")
}
