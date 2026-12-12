package main

func pushDominoes(dominoes string) string {
	row := []byte(dominoes)
	var queue []int
	for i, c := range row {
		if c != '.' {
			queue = append(queue, i)
		}
	}
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		if row[i] == 'L' && i > 0 && row[i-1] == '.' {
			row[i-1] = 'L'
			queue = append(queue, i-1)
		}
		if row[i] == 'R' && i+1 < len(row) && row[i+1] == '.' {
			if i+2 < len(row) && row[i+2] == 'L' {
				queue = queue[1:]
			} else {
				row[i+1] = 'R'
				queue = append(queue, i+1)
			}
		}
	}
	return string(row)
}
