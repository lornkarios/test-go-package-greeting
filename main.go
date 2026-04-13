package greetings

import (
	"errors"
	"fmt"
)

func Hello(name string) (string, error) {
	if name == "" {
		return "", errors.New("Empty name")
	}
	fmt.Printf("Hi, %v and welcome", name)
	return name, nil
}
