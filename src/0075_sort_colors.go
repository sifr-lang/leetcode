package main

func sortColors(nums []int) {
	var counts [3]int
	for _, x := range nums {
		counts[x]++
	}
	i := 0
	for color, count := range counts {
		for range count {
			nums[i] = color
			i++
		}
	}
}
