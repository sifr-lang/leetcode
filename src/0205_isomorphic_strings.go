package main

func isIsomorphic(s, t string) bool {
	forward, back := map[byte]byte{}, map[byte]byte{}
	if len(s) != len(t) {
		return false
	}
	for i := range len(s) {
		a, b := s[i], t[i]
		if x, ok := forward[a]; ok && x != b {
			return false
		}
		if x, ok := back[b]; ok && x != a {
			return false
		}
		forward[a], back[b] = b, a
	}
	return true
}
