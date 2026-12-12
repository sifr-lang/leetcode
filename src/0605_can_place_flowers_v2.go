package main

func canPlaceFlowers(flowerbed []int, n int) bool {
	count := 0
	for i, v := range flowerbed {
		if v != 0 {
			continue
		}
		left := i == 0 || flowerbed[i-1] == 0
		right := i+1 == len(flowerbed) || flowerbed[i+1] == 0
		if left && right {
			flowerbed[i] = 1
			count++
		}
	}
	return count >= n
}
