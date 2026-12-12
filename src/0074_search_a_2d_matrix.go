package main

import "slices"

func searchMatrix(matrix [][]int, target int) bool {
	for lo, hi := 0, len(matrix); lo < hi; {
		mid := (lo + hi) / 2
		row := matrix[mid]
		if target < row[0] {
			hi = mid
		} else if target > row[len(row)-1] {
			lo = mid + 1
		} else {
			_, found := slices.BinarySearch(row, target)
			return found
		}
	}
	return false
}
