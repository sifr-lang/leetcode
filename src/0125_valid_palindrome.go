package main

import "unicode"

func isPalindrome(s string) bool {
	var letters []rune
	for _, c := range s {
		if unicode.IsLetter(c) || unicode.IsNumber(c) {
			letters = append(letters, unicode.ToLower(c))
		}
	}
	for i, j := 0, len(letters)-1; i < j; i, j = i+1, j-1 {
		if letters[i] != letters[j] {
			return false
		}
	}
	return true
}
