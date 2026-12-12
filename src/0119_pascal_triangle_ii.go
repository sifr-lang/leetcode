package main

func getRow(rowIndex int) []int {
	if rowIndex == 0 {
		return []int{1}
	}
	prev := getRow(rowIndex - 1)
	row := []int{1}
	for i := 1; i < len(prev); i++ {
		row = append(row, prev[i-1]+prev[i])
	}
	return append(row, 1)
}
