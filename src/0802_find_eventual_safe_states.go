package main

func eventualSafeNodes(graph [][]int) []int {
	safe := map[int]bool{}
	var visit func(int) bool
	visit = func(i int) bool {
		if ok, known := safe[i]; known {
			return ok
		}
		safe[i] = false
		for _, next := range graph[i] {
			if !visit(next) {
				return false
			}
		}
		safe[i] = true
		return true
	}
	var result []int
	for i := range graph {
		if visit(i) {
			result = append(result, i)
		}
	}
	return result
}
