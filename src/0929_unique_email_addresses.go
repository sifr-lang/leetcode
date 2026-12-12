package main

import "strings"

func numUniqueEmails(emails []string) int {
	unique := map[string]bool{}
	for _, email := range emails {
		local, domain, _ := strings.Cut(email, "@")
		local, _, _ = strings.Cut(local, "+")
		unique[strings.ReplaceAll(local, ".", "")+"@"+domain] = true
	}
	return len(unique)
}
