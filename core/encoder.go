package core

import (
	"fmt"
	"regexp"
	"strings"
)

// Regular expression to detect encoded patterns like "[5 #]"
var encodedPattern = regexp.MustCompile(`\[(\d+) (.*?)\]`)

// Function to encode repeated patterns with a maximum pattern length of 2
func Encode(input string) (string, error) {
	// If input already follows the encoded format, return it as is
	if encodedPattern.MatchString(input) {
		return "", fmt.Errorf("input appears to be already encoded or partially encoded")
	}

	var result []string
	n := len(input)

	for i := 0; i < n; {
		var maxLen, repeatCount int
		var selectedPattern string

		// Try pattern lengths of 1 and 2 only
		for length := 1; length <= 2 && i+length <= n; length++ {
			pattern := input[i : i+length]
			count := 1
			start := i + length

			// Count occurrences of the pattern
			for start+length <= n && input[start:start+length] == pattern {
				count++
				start += length
			}

			// If we found a larger repeating sequence, update selection
			if count > 1 && count*length > maxLen {
				maxLen = count * length
				repeatCount = count
				selectedPattern = pattern
			}
		}

		// If a repeating pattern was found, encode it
		if maxLen > 1 {
			result = append(result, fmt.Sprintf("[%d %s]", repeatCount, selectedPattern))
			i += maxLen
		} else {
			// Otherwise, take a single character as it is
			result = append(result, string(input[i]))
			i++
		}
	}

	encodedTxt := strings.Join(result, "")
	return encodedTxt, nil
}
