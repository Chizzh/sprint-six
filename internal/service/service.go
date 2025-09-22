package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(text string) (string, error) {
	if text == "" {
		return "", fmt.Errorf("empty string")
	}

	text = strings.TrimSpace(text)
	
	if isMorse(text) {
		return morse.ToText(text), nil
	}
	return morse.ToMorse(text), nil
}

func isMorse(text string) bool {
	if text == "" {
		return false
	}
	
	for _, ch := range text {
		if ch != '.' && ch != '-' && ch != ' ' {
			return false
		}
	}
	return true
}