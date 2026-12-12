package main

import "slices"

func convertToTitle(columnNumber int) string {
	var title []byte
	for columnNumber > 0 {
		columnNumber--
		title = append(title, 'A'+byte(columnNumber%26))
		columnNumber /= 26
	}
	slices.Reverse(title)
	return string(title)
}
