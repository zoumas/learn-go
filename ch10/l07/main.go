package main

import "strings"

func countDistinctWords(messages []string) int {
	m := make(map[string]struct{})
	for _, msg := range messages {
		for _, word := range strings.Fields(strings.ToLower(msg)) {
			m[word] = struct{}{}
		}
	}
	return len(m)
}
