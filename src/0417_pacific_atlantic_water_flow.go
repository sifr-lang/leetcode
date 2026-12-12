package main

func pacificAtlantic(heights [][]int) [][]int {
	rows, cols := len(heights), len(heights[0])
	type ocean map[[2]int]bool
	pacific, atlantic := ocean{}, ocean{}
	var visit func(int, int, int, ocean)
	visit = func(i, j, prev int, seen ocean) {
		p := [2]int{i, j}
		if i < 0 || i >= rows || j < 0 || j >= cols || seen[p] || heights[i][j] < prev {
			return
		}
		seen[p] = true
		h := heights[i][j]
		visit(i-1, j, h, seen)
		visit(i+1, j, h, seen)
		visit(i, j-1, h, seen)
		visit(i, j+1, h, seen)
	}
	for i := range rows {
		visit(i, 0, 0, pacific)
		visit(i, cols-1, 0, atlantic)
	}
	for j := range cols {
		visit(0, j, 0, pacific)
		visit(rows-1, j, 0, atlantic)
	}
	var result [][]int
	for i := range rows {
		for j := range cols {
			p := [2]int{i, j}
			if pacific[p] && atlantic[p] {
				result = append(result, []int{i, j})
			}
		}
	}
	return result
}
