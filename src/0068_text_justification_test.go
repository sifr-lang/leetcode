package main

import "testing"

func TestExample1(t *testing.T) {
	checkSlice(t,
		fullJustify([]string{"This", "is", "an", "example", "of", "text", "justification."}, 16),
		[]string{"This    is    an", "example  of text", "justification.  "},
	)
}

func TestExample2(t *testing.T) {
	checkSlice(t,
		fullJustify([]string{"What", "must", "be", "acknowledgment", "shall", "be"}, 16),
		[]string{"What   must   be", "acknowledgment  ", "shall be        "},
	)
}

func TestExample3(t *testing.T) {
	checkSlice(t,
		fullJustify(
			[]string{
				"Science",
				"is",
				"what",
				"we",
				"understand",
				"well",
				"enough",
				"to",
				"explain",
				"to",
				"a",
				"computer.",
				"Art",
				"is",
				"everything",
				"else",
				"we",
				"do",
			},
			20,
		),
		[]string{
			"Science  is  what we",
			"understand      well",
			"enough to explain to",
			"a  computer.  Art is",
			"everything  else  we",
			"do                  ",
		},
	)
}
