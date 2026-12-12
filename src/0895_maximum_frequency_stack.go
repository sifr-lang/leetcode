package main

type FreqStack struct {
	counts  map[int]int
	stacks  map[int][]int
	highest int
}

func Constructor() FreqStack { return FreqStack{counts: map[int]int{}, stacks: map[int][]int{}} }

func (s *FreqStack) Push(val int) {
	s.counts[val]++
	n := s.counts[val]
	s.highest = max(s.highest, n)
	s.stacks[n] = append(s.stacks[n], val)
}

func (s *FreqStack) Pop() int {
	stack := s.stacks[s.highest]
	v := stack[len(stack)-1]
	s.stacks[s.highest] = stack[:len(stack)-1]
	if len(stack) == 1 {
		s.highest--
	}
	s.counts[v]--
	return v
}
