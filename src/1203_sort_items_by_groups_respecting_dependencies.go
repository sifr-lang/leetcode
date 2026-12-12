package main

func topologicalSort(successors [][]int, indegree []int, n int) []int {
	var queue, order []int
	for i := range n {
		if indegree[i] == 0 {
			queue = append(queue, i)
		}
	}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		order = append(order, node)
		for _, next := range successors[node] {
			indegree[next]--
			if indegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if len(order) != n {
		return nil
	}
	return order
}

func sortItems(n, m int, group []int, beforeItems [][]int) []int {
	for i, g := range group {
		if g == -1 {
			group[i] = m
			m++
		}
	}
	groups, items := make([][]int, m), make([][]int, n)
	groupDegree, itemDegree := make([]int, m), make([]int, n)
	for i, before := range beforeItems {
		for _, prev := range before {
			items[prev] = append(items[prev], i)
			itemDegree[i]++
			a, b := group[prev], group[i]
			if a != b {
				groups[a] = append(groups[a], b)
				groupDegree[b]++
			}
		}
	}
	groupOrder := topologicalSort(groups, groupDegree, m)
	itemOrder := topologicalSort(items, itemDegree, n)
	if len(groupOrder) == 0 || len(itemOrder) == 0 {
		return nil
	}
	grouped := make([][]int, m)
	for _, i := range itemOrder {
		g := group[i]
		grouped[g] = append(grouped[g], i)
	}
	var result []int
	for _, g := range groupOrder {
		result = append(result, grouped[g]...)
	}
	return result
}
