package main

func isValidPassword(password string) bool {
	l := len(password)
	if l < 5 || l > 12 {
		return false
	}

	var hasUpper, hasDigit bool
	for _, r := range password {
		if r >= 'A' && r <= 'Z' {
			hasUpper = true
		} else if r >= '0' && r <= '9' {
			hasDigit = true
		}
	}

	return hasUpper && hasDigit
}
