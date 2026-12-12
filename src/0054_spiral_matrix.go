package main

func spiralOrder(matrix [][]int) []int {
	top, bottom, left, right := 0, len(matrix)-1, 0, len(matrix[0])-1
	var result []int
	for left <= right && top <= bottom {
		result = append(result, matrix[top][left:right+1]...)
		top++
		for i := top; i <= bottom; i++ {
			result = append(result, matrix[i][right])
		}
		right--
		if top > bottom || left > right {
			break
		}
		for j := right; j >= left; j-- {
			result = append(result, matrix[bottom][j])
		}
		bottom--
		for i := bottom; i >= top; i-- {
			result = append(result, matrix[i][left])
		}
		left++
	}
	return result
}
