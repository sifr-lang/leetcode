package main

func generateParenthesis(n int) []string {
	var result []string
	buf := make([]byte, 2*n)
	var visit func(int, int)
	visit = func(open, closed int) {
		i := open + closed
		if i == len(buf) {
			result = append(result, string(buf))
			return
		}
		if open < n {
			buf[i] = '('
			visit(open+1, closed)
		}
		if closed < open {
			buf[i] = ')'
			visit(open, closed+1)
		}
	}
	visit(0, 0)
	return result
}
