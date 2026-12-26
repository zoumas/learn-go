package main

func maxMessages(thresh int) int {
	var sum int
	for i := 0; ; i++ {
		sum += 100 + i
		if sum > thresh {
			return i
		}
	}
}
