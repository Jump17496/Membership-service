package util

import (
	"slices"
	"strings"
)

func ValidateCutStringByDot(input string) string {
	index := strings.Index(input, ".")
	if index == -1 {
		// No dot found, return the original string
		return input
	}
	// Split the string at the dot
	return input[:index]
}

func ValidatePossibleValues(value string, allowedValues []string) bool {
	return slices.Contains(allowedValues, value)
}
