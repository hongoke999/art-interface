package core

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Decode expands encoded sequences like "[5 #]" → "#####" also supports multi-line input.
func Decode(input string) (string, error) {
	var output strings.Builder
	
	// Regular expression to find patterns like "[5 #]"
	re := regexp.MustCompile(`\[(\d+) (.*?)\]`)  

		// If input already follows the encoded format, return it as is
	if !re.MatchString(input) {
		return "", fmt.Errorf("input appears to be already decoded or partially decoded")
	}
	
	// Split input into lines for processing
	lines := strings.Split(input, "\n")
	
	for i, line := range lines {
		var lineOutput strings.Builder
		cursor := 0
		
		// Validate unbalanced brackets
		if err := validateBrackets(line); err != nil {
			return "", err
		}		
		
		// Detect invalid sequences
		if _, err := catchInvalidSequences(line, re); err != nil {
			return "", err
		}		

		// Process valid sequences
		matches := re.FindAllStringSubmatchIndex(line, -1)
		for _, match := range matches {
			// Append content before match
			lineOutput.WriteString(line[cursor:match[0]])

			// Extract repeat count and character sequence
			countStr := line[match[2]:match[3]]
			repeatSeq := line[match[4]:match[5]]

			// Ensure repeat sequence is not empty
			if repeatSeq == "" {
				return "", fmt.Errorf("error: missing repeat sequence in %s", line[match[0]:match[1]])
			}

			// Ensure no nested brackets allowed
			if hasNestedBrackets(line) {
				return "", fmt.Errorf("error: nested brackets not allowed")
			}

			// Convert count to integer
			count, err := parseValidNumber(countStr)
			if err != nil {
				return "", fmt.Errorf("invalid number format in %q: %w", line, err)
			}

			// Repeat the sequence
			lineOutput.WriteString(strings.Repeat(repeatSeq, count))

			// Move cursor forward
			cursor = match[1]
		}

		// Append remaining part of the line
		lineOutput.WriteString(line[cursor:])

		// Append processed line to output
		output.WriteString(lineOutput.String())

		// Preserve newlines
		if i < len(lines)-1 {
			output.WriteString("\n")
		}
	}

	return output.String(), nil
}

// ensures that the brackets are properly balanced
func validateBrackets(line string) error {
	stack := 0
	for _, ch := range line {
		if ch == '[' {
			stack++
		} else if ch == ']' {
			stack--
		}
		if stack < 0 {
			return fmt.Errorf("error: unbalanced brackets \"[\" - %v", line)
		}
	}
	if stack != 0 {
		return fmt.Errorf("error: unbalanced brackets \"]\" - %v", line)
	}
	return nil
}

// ensures the count is a positive, non-zero integer
func parseValidNumber(numStr string) (int, error) {
	// Ensure the string contains only digits and is not zero
	if matched, _ := regexp.MatchString(`^0$|[^0-9]`, numStr); matched {
		return 0, fmt.Errorf("must be a positive non-zero integer")
	}	
	
	// Convert to integer
	num, err := strconv.Atoi(numStr)
	if err != nil || num <= 0 {
		return 0, fmt.Errorf("must be a positive non-zero integer 2")
	}	
		
	return num, nil
}

// detects nested brackets
func hasNestedBrackets(s string) bool {
	count := 0 // Track open brackets

	for _, char := range s {
		if char == '[' {
			count++
			if count > 1 { // If more than one open bracket exists, it's nested
				return true
			}
		} else if char == ']' {
			count--
			if count < 0 { // More closing than opening brackets -> Invalid
				return false
			}
		}
	}

	// If count is not zero, brackets are unbalanced
	return false
}

// detects invalid sequences
func catchInvalidSequences(str string, re *regexp.Regexp) (string, error) {
	invalidPattern := regexp.MustCompile(`\[.*?\]`)
	invalidMatches := invalidPattern.FindAllString(str, -1)

	patterns := []string{`\[[\w]+\s.\]`,`\[\d+\s\]`,`\[\s+\]`,`\[\d+_.\]`,`\[\d+.\]`,`\[\s+.\]`, `\[-\d+\s+.\]`}
	specificInvalidPatterns := []*regexp.Regexp{}

	for _, pattern := range patterns {
		regex := regexp.MustCompile(pattern)
		specificInvalidPatterns = append(specificInvalidPatterns, regex)
	}

	for _, invalid := range invalidMatches {
		if !re.MatchString(invalid) {			
			if specificInvalidPatterns[0].MatchString(invalid) {
				return "", fmt.Errorf("error: %s is not a number", invalid[strings.Index(invalid, "[")+1:strings.Index(invalid, " ")]) 
			}
			if specificInvalidPatterns[1].MatchString(invalid) {
				return "", fmt.Errorf("error: empty repeat sequence")
			}
			if specificInvalidPatterns[2].MatchString(invalid) {
				return "", fmt.Errorf("error: empty brackets")
			}
			if specificInvalidPatterns[3].MatchString(invalid) {
				return "", fmt.Errorf("error: no space inside brackets")
			}
			if specificInvalidPatterns[4].MatchString(invalid) {
				return "", fmt.Errorf("error: missing space between number and sequence")
			}
			if specificInvalidPatterns[5].MatchString(invalid) {
				return "", fmt.Errorf("error: missing repeat count")
			}
			if specificInvalidPatterns[6].MatchString(invalid) {
				return "", fmt.Errorf("error: %s must be positive number", invalid[strings.Index(invalid, "[")+1:strings.Index(invalid, " ")])
			}
			return "", fmt.Errorf("invalid format: %s", invalid)
		}
	}
	return "", nil
}