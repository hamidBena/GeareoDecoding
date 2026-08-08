package dialogs

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

type InputReader interface {
	ReadString(delim byte) (string, error)
}

// promptString asks for a string.
func PromptText(reader InputReader, label string) (string, error) {
	fmt.Printf("%s: ", label)

	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}

	return strings.TrimSpace(line), nil
}

// promptOptionalString asks for an optional string.
func PromptOptionalText(reader InputReader, label string) (string, error) {
	value, err := PromptText(reader, label)
	if err != nil {
		return "", err
	}

	if value == "" {
		return "", nil
	}

	return value, nil
}

// promptInt asks for an integer.
func PromptInt(reader InputReader, label string) (int, error) {
	for {
		value, err := PromptText(reader, label)
		if err != nil {
			return 0, err
		}

		n, err := strconv.Atoi(value)
		if err == nil {
			return n, nil
		}

		fmt.Println("Please enter a valid integer.")
	}
}

// promptOptionalInt asks for an optional integer.
func PromptOptionalInt(reader InputReader, label string) (*int, error) {
	for {
		value, err := PromptText(reader, label+" (leave blank to skip)")
		if err != nil {
			return nil, err
		}

		if value == "" {
			return nil, nil
		}

		n, err := strconv.Atoi(value)
		if err == nil {
			return &n, nil
		}

		fmt.Println("Please enter a valid integer.")
	}
}

// promptFloat asks for a float64.
func PromptFloat(reader InputReader, label string) (float64, error) {
	for {
		value, err := PromptText(reader, label)
		if err != nil {
			return 0, err
		}

		n, err := strconv.ParseFloat(value, 64)
		if err == nil {
			return n, nil
		}

		fmt.Println("Please enter a valid number.")
	}
}

// promptOptionalFloat asks for an optional float64.
func PromptOptionalFloat(reader InputReader, label string) (*float64, error) {
	for {
		value, err := PromptText(reader, label+" (leave blank to skip)")
		if err != nil {
			return nil, err
		}

		if value == "" {
			return nil, nil
		}

		n, err := strconv.ParseFloat(value, 64)
		if err == nil {
			return &n, nil
		}

		fmt.Println("Please enter a valid number.")
	}
}

// promptYesNo asks a simple yes/no question and returns true for yes.
func PromptYesNo(reader InputReader, label string) (bool, error) {
	fmt.Printf("%s (y/N): ", label)

	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return false, err
	}

	v := strings.TrimSpace(line)
	return strings.EqualFold(v, "y") || strings.EqualFold(v, "yes"), nil
}

// promptOptionalYesNo asks a yes/no question that can be skipped.
func PromptOptionalYesNo(reader InputReader, label string) (*bool, error) {
	for {
		fmt.Printf("%s (y/n, Enter to skip): ", label)

		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return nil, err
		}

		v := strings.TrimSpace(line)
		if v == "" {
			return nil, nil
		}

		if strings.EqualFold(v, "y") || strings.EqualFold(v, "yes") {
			b := true
			return &b, nil
		}

		if strings.EqualFold(v, "n") || strings.EqualFold(v, "no") {
			b := false
			return &b, nil
		}

		fmt.Println("Please enter y or n.")
	}
}
