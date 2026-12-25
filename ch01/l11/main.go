package main

import "fmt"

func main() {
	var username string = "presidentSkroob" //nolint:staticcheck // ST1023: the lesson shows the explicit type
	var password string = "12345"           //nolint:staticcheck // ST1023: the lesson shows the explicit type

	// don't edit below this line
	fmt.Println("Authorization: Basic", username+":"+password)
}
