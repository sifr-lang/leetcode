package main

func findPeakElement(nums []int) int {
	for l, r := 0, len(nums)-1; l <= r; {
		mid := (l + r) / 2
		if mid+1 < len(nums) && nums[mid] < nums[mid+1] {
			l = mid + 1
		} else if mid > 0 && nums[mid] < nums[mid-1] {
			r = mid - 1
		} else {
			return mid
		}
	}
	return -1
}
