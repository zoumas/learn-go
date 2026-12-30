package main

type envelope[T any] struct {
	recipient string
	payload   T
}

func createEnvelopes[T any](recipients []string, payload T) []envelope[T] {
	var envelopes []envelope[T]
	for _, r := range recipients {
		envelopes = append(envelopes, envelope[T]{
			recipient: r,
			payload:   payload,
		})
	}
	return envelopes
}
