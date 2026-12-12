package main

func canFinish(numCourses int, prerequisites [][]int) bool {
	prereqs := make([][]int, numCourses)
	for _, edge := range prerequisites {
		prereqs[edge[0]] = append(prereqs[edge[0]], edge[1])
	}
	visiting := map[int]bool{}
	var visit func(int) bool
	visit = func(course int) bool {
		if visiting[course] {
			return false
		}
		if len(prereqs[course]) == 0 {
			return true
		}
		visiting[course] = true
		for _, pre := range prereqs[course] {
			if !visit(pre) {
				return false
			}
		}
		delete(visiting, course)
		prereqs[course] = nil
		return true
	}
	for i := range numCourses {
		if !visit(i) {
			return false
		}
	}
	return true
}
