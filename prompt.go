package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"
)

// InputReader captures the minimum API we need from bufio.Reader.
type InputReader interface {
	ReadString(delim byte) (string, error)
}

func (a *App) promptText(label string) (string, error) {
	fmt.Printf("%s: ", label)
	line, err := a.reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}

	value := strings.TrimSpace(line)
	if value == "" {
		return "", fmt.Errorf("%s cannot be empty", label)
	}

	return value, nil
}

func (a *App) promptOptionalText(label string) (string, error) {
	fmt.Printf("%s (optional): ", label)
	line, err := a.reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}

	return strings.TrimSpace(line), nil
}

func (a *App) promptInt(label string) (int, error) {
	fmt.Printf("%s: ", label)
	line, err := a.reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return 0, err
	}

	value := strings.TrimSpace(line)
	num, convErr := strconv.Atoi(value)
	if convErr != nil {
		return 0, fmt.Errorf("please enter a valid number")
	}

	return num, nil
}

func (a *App) prompt2Dcoordinates(label string) (int, int, error) {
	fmt.Printf("%s (x, y): ", label)
	line, err := a.reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return 0, 0, err
	}

	value := strings.TrimSpace(line)
	parts := strings.Split(value, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("please enter two comma-separated numbers")
	}

	x, convErr := strconv.Atoi(strings.TrimSpace(parts[0]))
	if convErr != nil {
		return 0, 0, fmt.Errorf("please enter a valid x coordinate")
	}

	y, convErr := strconv.Atoi(strings.TrimSpace(parts[1]))
	if convErr != nil {
		return 0, 0, fmt.Errorf("please enter a valid y coordinate")
	}

	return x, y, nil
}
