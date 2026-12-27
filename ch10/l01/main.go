package main

import "errors"

func getUserMap(names []string, phoneNumbers []int) (map[string]user, error) {
	if len(names) != len(phoneNumbers) {
		return nil, errors.New("invalid sizes")
	}
	m := make(map[string]user)

	for i, n := range names {
		m[n] = user{
			name:        n,
			phoneNumber: phoneNumbers[i],
		}
	}
	return m, nil
}

type user struct {
	name        string
	phoneNumber int
}
