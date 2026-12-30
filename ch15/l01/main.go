package main

func getLast[T any](s []T) T {
	l := len(s)
	if l == 0 {
		var z T
		return z
	}
	return s[l-1]
}
