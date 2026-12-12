package main

func openLock(deadends []string, target string) int {
	seen := map[string]bool{}
	for _, s := range deadends {
		seen[s] = true
	}
	if seen["0000"] {
		return -1
	}
	queue := []string{"0000"}
	seen["0000"] = true
	for steps := 0; len(queue) > 0; steps++ {
		for range len(queue) {
			code := queue[0]
			queue = queue[1:]
			if code == target {
				return steps
			}
			for i := range 4 {
				for _, delta := range []byte{1, 9} {
					next := []byte(code)
					next[i] = '0' + (code[i]-'0'+delta)%10
					if !seen[string(next)] {
						seen[string(next)] = true
						queue = append(queue, string(next))
					}
				}
			}
		}
	}
	return -1
}
