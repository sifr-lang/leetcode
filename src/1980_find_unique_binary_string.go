package main

func findDifferentBinaryString(nums []string) string {
	out := make([]byte, len(nums))
	for i, row := range nums {
		if row[i] == '0' {
			out[i] = '1'
		} else {
			out[i] = '0'
		}
	}
	return string(out)
}
