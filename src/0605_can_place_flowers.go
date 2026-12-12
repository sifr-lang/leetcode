package main

func canPlaceFlowers(flowerbed []int, n int) bool {
	for i, x := range flowerbed {
		if x == 0 && (i == 0 || flowerbed[i-1] == 0) && (i+1 == len(flowerbed) || flowerbed[i+1] == 0) {
			flowerbed[i] = 1
			n--
		}
	}
	return n <= 0
}
