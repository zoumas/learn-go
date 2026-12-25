package main

import "fmt"

func main() {
	var insufficientFundMessage string = "Purchase failed. Insufficient funds." //nolint:staticcheck // ST1023: the starter has the explicit type
	var purchaseSuccessMessage string = "Purchase successful."                  //nolint:staticcheck // ST1023: the starter has the explicit type
	var accountBalance float64 = 100.0                                          //nolint:staticcheck // ST1023: the starter has the explicit type
	var bulkMessageCost float64 = 75.0                                          //nolint:staticcheck // ST1023: the starter has the explicit type
	var isPremiumUser bool = true                                               //nolint:staticcheck // ST1023: the starter has the explicit type
	var discountRate float64 = 0.10                                             //nolint:staticcheck // ST1023: the starter has the explicit type
	var finalCost float64

	// don't edit above this line

	finalCost = bulkMessageCost
	if isPremiumUser {
		finalCost *= (1.0 - discountRate)
	}

	if finalCost > accountBalance {
		fmt.Println(insufficientFundMessage)
	} else {
		accountBalance -= finalCost
		fmt.Println(purchaseSuccessMessage)
	}

	// don't edit below this line

	fmt.Println("Account balance:", accountBalance)
}
