package main

func distinctNames(ideas []string) int {
	groups := map[byte]map[string]bool{}
	for _, word := range ideas {
		c := word[0]
		if groups[c] == nil {
			groups[c] = map[string]bool{}
		}
		groups[c][word[1:]] = true
	}
	total := 0
	for i, a := range groups {
		for j, b := range groups {
			if i >= j {
				continue
			}
			shared := 0
			for suffix := range a {
				if b[suffix] {
					shared++
				}
			}
			total += 2 * (len(a) - shared) * (len(b) - shared)
		}
	}
	return total
}
