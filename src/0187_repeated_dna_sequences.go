package main

import (
	"maps"
	"slices"
)

func findRepeatedDnaSequences(s string) []string {
	seen, repeated := map[string]bool{}, map[string]bool{}
	for i := 0; i+10 <= len(s); i++ {
		seq := s[i : i+10]
		if seen[seq] {
			repeated[seq] = true
		}
		seen[seq] = true
	}
	return slices.Sorted(maps.Keys(repeated))
}
