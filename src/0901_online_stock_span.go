package main

type quote struct{ price, span int }

type StockSpanner struct{ stack []quote }

func Constructor() StockSpanner { return StockSpanner{} }

func (s *StockSpanner) Next(price int) int {
	span := 1
	for len(s.stack) > 0 {
		top := s.stack[len(s.stack)-1]
		if top.price > price {
			break
		}
		span += top.span
		s.stack = s.stack[:len(s.stack)-1]
	}
	s.stack = append(s.stack, quote{price, span})
	return span
}
