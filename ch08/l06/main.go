package main

func countConnections(groupSize int) int {
	var n int
	for i := 1; i <= groupSize; i++ {
		n += groupSize - i
	}
	return n
}
