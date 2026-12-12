package main

func canCompleteCircuit(gas, cost []int) int {
	total, tank, start := 0, 0, 0
	for i, x := range gas {
		diff := x - cost[i]
		total += diff
		tank += diff
		if tank < 0 {
			start = i + 1
			tank = 0
		}
	}
	if total < 0 {
		return -1
	}
	return start
}
