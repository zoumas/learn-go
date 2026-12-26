package main

import "fmt"

func (e email) cost() int {
	if e.isSubscribed {
		return 2 * len(e.body)
	}
	return 5 * len(e.body)
}

func (e email) format() string {
	if e.isSubscribed {
		return fmt.Sprintf("'%s' | Subscribed", e.body)
	}
	return fmt.Sprintf("'%s' | Not Subscribed", e.body)
}

type expense interface { //nolint:unused // course declares it; the test calls the methods on email directly
	cost() int
}

type formatter interface { //nolint:unused // course declares it; the test calls the methods on email directly
	format() string
}

type email struct {
	isSubscribed bool
	body         string
}
