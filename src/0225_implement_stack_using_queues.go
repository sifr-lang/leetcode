package main

type MyStack struct{ data []int }

func Constructor() MyStack { return MyStack{} }

func (s *MyStack) Push(x int) { s.data = append(s.data, x) }

func (s *MyStack) Pop() int {
	v := s.Top()
	s.data = s.data[:len(s.data)-1]
	return v
}

func (s *MyStack) Top() int { return s.data[len(s.data)-1] }

func (s *MyStack) Empty() bool { return len(s.data) == 0 }
