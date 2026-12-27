package main

func sum(nums ...int) int {
	var acc int
	for i := range len(nums) {
		acc += nums[i]
	}
	return acc
}
