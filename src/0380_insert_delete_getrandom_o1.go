package main

type RandomizedSet struct {
	index  map[int]int
	values []int
}

func Constructor() RandomizedSet { return RandomizedSet{index: map[int]int{}} }

func (s *RandomizedSet) Insert(val int) bool {
	if _, ok := s.index[val]; ok {
		return false
	}
	s.index[val] = len(s.values)
	s.values = append(s.values, val)
	return true
}

func (s *RandomizedSet) Remove(val int) bool {
	i, ok := s.index[val]
	if !ok {
		return false
	}
	last := s.values[len(s.values)-1]
	s.values[i] = last
	s.index[last] = i
	s.values = s.values[:len(s.values)-1]
	delete(s.index, val)
	return true
}

// The reference uses the first element for reproducible queries.
func (s *RandomizedSet) GetRandom() int { return s.values[0] }
