package main

type checkIn struct {
	station string
	time    int
}

type stats struct{ total, count int }

type UndergroundSystem struct {
	active map[int]checkIn
	routes map[[2]string]stats
}

func Constructor() UndergroundSystem {
	return UndergroundSystem{map[int]checkIn{}, map[[2]string]stats{}}
}

func (s *UndergroundSystem) CheckIn(id int, station string, t int) {
	s.active[id] = checkIn{station, t}
}

func (s *UndergroundSystem) CheckOut(id int, station string, t int) {
	start := s.active[id]
	delete(s.active, id)
	route := [2]string{start.station, station}
	v := s.routes[route]
	v.total += t - start.time
	v.count++
	s.routes[route] = v
}

func (s *UndergroundSystem) GetAverageTime(start, end string) float64 {
	v := s.routes[[2]string{start, end}]
	return float64(v.total) / float64(v.count)
}
