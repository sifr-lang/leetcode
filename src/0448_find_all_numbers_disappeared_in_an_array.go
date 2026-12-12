package main

func findDisappearedNumbers(nums []int) []int {
	for _, x := range nums {
		if x < 0 {
			x = -x
		}
		if nums[x-1] > 0 {
			nums[x-1] *= -1
		}
	}
	var missing []int
	for i, x := range nums {
		if x > 0 {
			missing = append(missing, i+1)
		}
	}
	return missing
}
