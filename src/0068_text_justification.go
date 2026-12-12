package main

import "strings"

func fullJustify(words []string, width int) []string {
	var lines []string
	for len(words) > 0 {
		count, letters := 1, len(words[0])
		for count < len(words) && letters+count+len(words[count]) <= width {
			letters += len(words[count])
			count++
		}
		var line strings.Builder
		if count == 1 || count == len(words) {
			line.WriteString(strings.Join(words[:count], " "))
			line.WriteString(strings.Repeat(" ", width-line.Len()))
		} else {
			spaces, gaps := width-letters, count-1
			for i, w := range words[:count] {
				if i > 0 {
					gap := spaces / gaps
					if i <= spaces%gaps {
						gap++
					}
					line.WriteString(strings.Repeat(" ", gap))
				}
				line.WriteString(w)
			}
		}
		lines = append(lines, line.String())
		words = words[count:]
	}
	return lines
}
