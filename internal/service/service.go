package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyInput = errors.New("service: empty input")

func Convert(input string) (string, error) {
	if strings.TrimSpace(input) == "" {
		return "", ErrEmptyInput
	}

	if strings.Trim(input, ".- \t\r\n") == "" {
		return morse.ToText(input), nil
	}

	return morse.ToMorse(input), nil
}
