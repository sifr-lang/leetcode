package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		numUniqueEmails([]string{
			"test.email+alex@leetcode.com",
			"test.e.mail+bob.cathy@leetcode.com",
			"testemail+david@lee.tcode.com",
		}),
		2,
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t, numUniqueEmails([]string{"a@leetcode.com", "b@leetcode.com", "c@leetcode.com"}), 3)
}
