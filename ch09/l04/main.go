package main

func getMessageCosts(messages []string) []float64 {
	costs := make([]float64, len(messages))
	for i := range len(messages) {
		costs[i] = 0.01 * float64(len(messages[i]))
	}
	return costs
}
