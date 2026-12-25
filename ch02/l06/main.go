package main

import "fmt"

func main() {
	var startup string = "Textio SMS service booting up..." //nolint:staticcheck // ST1023: the starter has the explicit type
	var message string = "Sending test message"             //nolint:staticcheck // ST1023: the starter has the explicit type
	var confirmation string = "Message sent!"               //nolint:staticcheck // ST1023: the starter has the explicit type

	// don't touch below this line

	fmt.Println(startup)
	fmt.Println(message)
	fmt.Println(confirmation)
}
