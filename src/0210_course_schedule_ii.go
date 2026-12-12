package main

func findOrder(numCourses int, prerequisites [][]int) []int {
	prereqs := make([][]int, numCourses)
	for _, edge := range prerequisites {
		prereqs[edge[0]] = append(prereqs[edge[0]], edge[1])
	}
	done, active := map[int]bool{}, map[int]bool{}
	var order []int
	var visit func(int) bool
	visit = func(course int) bool {
		if active[course] {
			return false
		}
		if done[course] {
			return true
		}
		active[course] = true
		for _, pre := range prereqs[course] {
			if !visit(pre) {
				return false
			}
		}
		delete(active, course)
		done[course] = true
		order = append(order, course)
		return true
	}
	for i := range numCourses {
		if !visit(i) {
			return nil
		}
	}
	return order
}
