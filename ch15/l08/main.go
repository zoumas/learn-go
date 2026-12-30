package main

type email struct {
	recipient string
	subject   string
}

type receipt struct {
	amount int
}

type inbox struct {
	events []any
}

func (in inbox) Select[T any]() []T {
	var filtered []T
	for _, e := range in.events {
		if v, ok := e.(T); ok {
			filtered = append(filtered, v)
		}
	}
	return filtered
}
