package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, mergeAlternately("abc", "pqr"), "apbqcr")
}

func TestExample2(t *testing.T) {
	checkEqual(t, mergeAlternately("ab", "pqrs"), "apbqrs")
}

func TestExample3(t *testing.T) {
	checkEqual(t, mergeAlternately("abcd", "pq"), "apbqcd")
}
