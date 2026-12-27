package main

import (
	"strings"
)

func removeProfanity(message *string) {
	if message == nil {
		return
	}
	v := *message

	v = strings.ReplaceAll(v, "fubb", "****")
	v = strings.ReplaceAll(v, "shiz", "****")
	v = strings.ReplaceAll(v, "witch", "*****")

	*message = v
}
