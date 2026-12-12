package main

type BrowserHistory struct {
	pages   []string
	current int
}

func Constructor(homepage string) BrowserHistory { return BrowserHistory{[]string{homepage}, 0} }

func (h *BrowserHistory) Visit(url string) {
	h.pages = append(h.pages[:h.current+1], url)
	h.current++
}

func (h *BrowserHistory) Back(steps int) string {
	h.current = max(0, h.current-steps)
	return h.pages[h.current]
}

func (h *BrowserHistory) Forward(steps int) string {
	h.current = min(len(h.pages)-1, h.current+steps)
	return h.pages[h.current]
}
