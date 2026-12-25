package main

import "fmt"

func main() {
	var username string //nolint:staticcheck // S1021: the lesson teaches var before := (1.4)
	username = "eddie_cabot"

	var isAdmin bool //nolint:staticcheck // S1021: the lesson teaches var before := (1.4)
	isAdmin = true

	var permissions int //nolint:staticcheck // S1021: the lesson teaches var before := (1.4)
	permissions = 0x1F

	var costPerSMS float64 //nolint:staticcheck // S1021: the lesson teaches var before := (1.4)
	costPerSMS = 0.05

	fmt.Println("username:", username)
	fmt.Println("isAdmin:", isAdmin)
	fmt.Println("permissions:", permissions)
	fmt.Println("costPerSMS:", costPerSMS)
}
