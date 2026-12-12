package main

func canConstruct(ransomNote, magazine string) bool {
	need, have := map[rune]int{}, map[rune]int{}
	for _, c := range ransomNote {
		need[c]++
	}
	for _, c := range magazine {
		have[c]++
	}
	for c, count := range need {
		if have[c] < count {
			return false
		}
	}
	return true
}
