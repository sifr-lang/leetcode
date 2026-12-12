package main

func letterCombinations(digits string) []string {
	if digits == "" {
		return nil
	}
	// Preserve the corpus order for 7.
	keys := [10]string{"", "", "abc", "def", "ghi", "jkl", "mno", "qprs", "tuv", "wxyz"}
	var result []string
	word := make([]byte, len(digits))
	var visit func(int)
	visit = func(i int) {
		if i == len(word) {
			result = append(result, string(word))
			return
		}
		letters := keys[digits[i]-'0']
		for j := range len(letters) {
			word[i] = letters[j]
			visit(i + 1)
		}
	}
	visit(0)
	return result
}
