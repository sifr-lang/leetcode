package main

func wallsAndGates(rooms [][]int) {
	type cell struct{ r, c int }
	seen := map[cell]bool{}
	var queue []cell
	add := func(i, j int) {
		p := cell{i, j}
		if i < 0 || i >= len(rooms) || j < 0 || j >= len(rooms[i]) || rooms[i][j] == -1 || seen[p] {
			return
		}
		seen[p] = true
		queue = append(queue, p)
	}
	for i, row := range rooms {
		for j, v := range row {
			if v == 0 {
				add(i, j)
			}
		}
	}
	for distance := 0; len(queue) > 0; distance++ {
		for range len(queue) {
			p := queue[0]
			queue = queue[1:]
			i, j := p.r, p.c
			rooms[i][j] = distance
			add(i+1, j)
			add(i-1, j)
			add(i, j+1)
			add(i, j-1)
		}
	}
}
