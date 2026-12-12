package main

func isBipartiteBFS(graph [][]int) bool {
	colors := make([]int, len(graph))
	for start := range graph {
		if colors[start] != 0 {
			continue
		}
		colors[start] = 1
		queue := []int{start}
		for len(queue) > 0 {
			node := queue[0]
			queue = queue[1:]
			for _, next := range graph[node] {
				if colors[next] == colors[node] {
					return false
				}
				if colors[next] == 0 {
					colors[next] = -colors[node]
					queue = append(queue, next)
				}
			}
		}
	}
	return true
}
