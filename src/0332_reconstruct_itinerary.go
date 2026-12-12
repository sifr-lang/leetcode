package main

import "slices"

func findItinerary(tickets [][]string) []string {
	adj := map[string][]string{}
	for _, t := range tickets {
		adj[t[0]] = append(adj[t[0]], t[1])
	}
	for _, dests := range adj {
		slices.Sort(dests)
	}
	var route []string
	var visit func(string)
	visit = func(src string) {
		for len(adj[src]) > 0 {
			dest := adj[src][0]
			adj[src] = adj[src][1:]
			visit(dest)
		}
		route = append(route, src)
	}
	visit("JFK")
	slices.Reverse(route)
	if len(route) != len(tickets)+1 {
		return nil
	}
	return route
}
