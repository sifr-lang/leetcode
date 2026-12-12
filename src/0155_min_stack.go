package main

type MinStack struct{ values, mins []int }

func Constructor() MinStack { return MinStack{} }

func (s *MinStack) Push(x int) {
	s.values = append(s.values, x)
	if len(s.mins) == 0 || x <= s.GetMin() {
		s.mins = append(s.mins, x)
	}
}

func (s *MinStack) Pop() {
	if s.Top() == s.GetMin() {
		s.mins = s.mins[:len(s.mins)-1]
	}
	s.values = s.values[:len(s.values)-1]
}

func (s *MinStack) Top() int { return s.values[len(s.values)-1] }

func (s *MinStack) GetMin() int { return s.mins[len(s.mins)-1] }
