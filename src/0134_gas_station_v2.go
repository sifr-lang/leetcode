package main

func canCompleteCircuit(gas, cost []int) int {
	start, total, tank := 0, 0, 0
	for i := range gas {
		total += gas[i] - cost[i]
		tank += gas[i] - cost[i]
		if tank < 0 {
			start, tank = i+1, 0
		}
	}
	if total >= 0 {
		return start
	}
	return -1
}
