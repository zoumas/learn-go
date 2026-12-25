package main

import "fmt"

func main() {
	var smsSendingLimit int //nolint:staticcheck // S1021: the lesson teaches var before := (1.4)
	smsSendingLimit = 1000
	fmt.Println("Your SMS sending limit is", smsSendingLimit)
}
