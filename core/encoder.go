package core

import (
	"fmt"
	"strings"
)

// Function to encode repeated patterns with a maximum pattern length of 2
func Encode(input string) (string, error) {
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
	return strings.Join(result, ""), nil
}


// // Encode compresses repeated characters into a compact format.
// func Encode(input string) string {
// 	var output strings.Builder
// 	length := len(input)

// 	// Iterate through input
// 	for i := 0; i < length; {
// 		char := input[i]
// 		count := 1

// 		// Count consecutive occurrences
// 		for i+1 < length && input[i+1] == char {
// 			count++
// 			i++
// 		}

// 		// Encode if character repeats, otherwise write as is
// 		if count > 2 || isNonAlphanumeric(rune(char)) && isNotControlCharacter(rune(char)) {
// 			output.WriteString(fmt.Sprintf("[%d %c]", count, char))
// 		} else {			
// 			chars := strings.Repeat(string(char), count)
// 			output.WriteString(chars)			
// 		}

// 		// Move to next character
// 		i++
// 	}

// 	return output.String()
// }

// func Encode(input string) string {
// 	// Find the smallest repeating pattern by trying all substrings
// 	for length := 1; length <= len(input)/2; length++ {
// 		// Check if the substring can form the input string by repeating
// 		substr := input[:length]
// 		repeated := strings.Repeat(substr, len(input)/length)
// 		if repeated == input {
// 			return fmt.Sprintf("[%d %s]", len(input)/length, substr)
// 		}
// 	}
// 	// Return empty string if no pattern is found
// 	return ""
// }

// func detectRepeatedPattern(input string) string {
// 	// Find the smallest repeating pattern by trying all substrings
// 	for length := 1; length <= len(input)/2; length++ {
// 		// Check if the substring can form the input string by repeating
// 		substr := input[:length]
// 		repeated := strings.Repeat(substr, len(input)/length)
// 		if repeated == input {
// 			return fmt.Sprintf("[%d %s]", len(input)/length, substr)
// 		}
// 	}
// 	// Return empty string if no pattern is found
// 	return ""
// }

// func isNonAlphanumeric(ch rune) bool {
// 	return !unicode.IsLetter(ch) && !unicode.IsDigit(ch)
// }

// func isNotControlCharacter(ch rune) bool {
// 	return !unicode.IsControl(ch)
// }


// encodeWithPattern function that encodes repeating patterns or characters
// func Encode(input string) string {
// 	var result strings.Builder
// 	count := 1

// 	// Loop through the string starting from the second character
// 	for i := 1; i < len(input); i++ {
// 		// If the current character is the same as the previous one, increase the count
// 		if input[i] == input[i-1] {
// 			count++
// 		} else {
// 			// If there was repetition, write the pattern
// 			if count > 1 {
// 				result.WriteString(fmt.Sprintf("[%d %c]", count, input[i-1]))
// 			} else {
// 				result.WriteString(string(input[i-1]))
// 			}
// 			count = 1 // Reset the count for the next character
// 		}
// 	}

// 	// Handle the last group of characters
// 	if count > 1 {
// 		result.WriteString(fmt.Sprintf("[%d %c]", count, input[len(input)-1]))
// 	} else {
// 		result.WriteString(string(input[len(input)-1]))
// 	}

// 	return result.String()
// }

