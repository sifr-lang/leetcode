package main

import "maps"

func checkIfPrerequisite(numCourses int, prerequisites, queries [][]int) []bool {
	adj := make([][]int, numCourses)
	for _, e := range prerequisites {
		adj[e[1]] = append(adj[e[1]], e[0])
	}
	memo := make([]map[int]bool, numCourses)
	var visit func(int) map[int]bool
	visit = func(course int) map[int]bool {
		if memo[course] != nil {
			return memo[course]
		}
		required := map[int]bool{course: true}
		for _, pre := range adj[course] {
			maps.Copy(required, visit(pre))
		}
		memo[course] = required
		return required
	}
	for i := range numCourses {
		visit(i)
	}
	result := make([]bool, len(queries))
	for i, q := range queries {
		result[i] = memo[q[1]][q[0]]
	}
	return result
}
