package main

import "strconv"

type Codec struct{ short, long map[string]string }

func Constructor() Codec { return Codec{map[string]string{}, map[string]string{}} }

func (c *Codec) Encode(url string) string {
	if short, ok := c.short[url]; ok {
		return short
	}
	short := "http://tinyurl.com/" + strconv.Itoa(len(c.short)+1)
	c.short[url], c.long[short] = short, url
	return short
}

func (c *Codec) Decode(short string) string { return c.long[short] }
