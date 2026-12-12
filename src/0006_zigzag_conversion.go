package main

import "strings"

func convert(s string, numRows int) string {
	if numRows <= 1 || len(s) <= numRows {
		return s
	}
	rows := make([]strings.Builder, numRows)
	row, step := 0, 1
	for _, c := range s {
		rows[row].WriteRune(c)
		if row == 0 {
			step = 1
		} else if row == numRows-1 {
			step = -1
		}
		row += step
	}
	var result strings.Builder
	for i := range rows {
		result.WriteString(rows[i].String())
	}
	return result.String()
}
