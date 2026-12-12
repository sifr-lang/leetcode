package main

import (
	"slices"
	"sort"
)

func successfulPairs(spells, potions []int, success int) []int {
	slices.Sort(potions)
	pairs := make([]int, len(spells))
	for i, spell := range spells {
		first := sort.Search(len(potions), func(j int) bool { return spell*potions[j] >= success })
		pairs[i] = len(potions) - first
	}
	return pairs
}
