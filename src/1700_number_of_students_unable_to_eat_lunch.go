package main

func countStudents(students, sandwiches []int) int {
	skipped := 0
	for len(students) > skipped {
		first := students[0]
		students = students[1:]
		if first == sandwiches[0] {
			sandwiches = sandwiches[1:]
			skipped = 0
		} else {
			students = append(students, first)
			skipped++
		}
	}
	return len(students)
}
