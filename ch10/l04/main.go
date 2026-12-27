package main

func updateCounts(messagedUsers []string, validUsers map[string]int) {
	for _, m := range messagedUsers {
		if _, ok := validUsers[m]; ok {
			validUsers[m]++
		}
	}
}
