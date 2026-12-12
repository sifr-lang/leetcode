package main

import "slices"

func accountsMerge(accounts [][]string) [][]string {
	parent, rank := make([]int, len(accounts)), make([]int, len(accounts))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	union := func(a, b int) {
		a, b = find(a), find(b)
		if a == b {
			return
		}
		if rank[a] < rank[b] {
			a, b = b, a
		}
		parent[b] = a
		if rank[a] == rank[b] {
			rank[a]++
		}
	}
	owners := map[string]int{}
	var emails []string
	for i, account := range accounts {
		for _, email := range account[1:] {
			if j, ok := owners[email]; ok {
				union(i, j)
			} else {
				owners[email] = i
				emails = append(emails, email)
			}
		}
	}
	groups := map[int]int{}
	var result [][]string
	for _, email := range emails {
		root := find(owners[email])
		i, ok := groups[root]
		if !ok {
			i = len(result)
			groups[root] = i
			result = append(result, []string{accounts[root][0]})
		}
		result[i] = append(result[i], email)
	}
	for _, group := range result {
		slices.Sort(group[1:])
	}
	return result
}
