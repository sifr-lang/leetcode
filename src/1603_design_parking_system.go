package main

type ParkingSystem struct{ remaining map[int]int }

func Constructor(big, medium, small int) ParkingSystem {
	return ParkingSystem{map[int]int{1: big, 2: medium, 3: small}}
}

func (p *ParkingSystem) AddCar(carType int) bool {
	if p.remaining[carType] == 0 {
		return false
	}
	p.remaining[carType]--
	return true
}
