package main

func getMonthlyPrice(tier string) int {
	const centsPerDollar = 100
	switch tier {
	case "basic":
		return 100 * centsPerDollar
	case "premium":
		return 150 * centsPerDollar
	case "enterprise":
		return 500 * centsPerDollar
	}
	return 0
}
