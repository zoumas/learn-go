package main

func bulkSend(numMessages int) float64 {
	var cost float64
	for i := range numMessages {
		cost += 1.0 + float64(i)*0.01
	}
	return cost
}
