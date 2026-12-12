package main

type NumArray struct{ prefix []int }

func Constructor(nums []int) NumArray {
	prefix := make([]int, len(nums)+1)
	for i, x := range nums {
		prefix[i+1] = prefix[i] + x
	}
	return NumArray{prefix}
}

func (a *NumArray) SumRange(left, right int) int { return a.prefix[right+1] - a.prefix[left] }
