package main

func getMessageWithRetries(primary, secondary, tertiary string) ([3]string, [3]int) {
	l1 := len(primary)
	l2 := l1 + len(secondary)
	l3 := l2 + len(tertiary)
	return [3]string{primary, secondary, tertiary}, [3]int{l1, l2, l3}
}
