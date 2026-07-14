package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var (
	ErrEmptyInput      = errors.New("empty input")
	ErrConversionFailed = errors.New("conversion failed: result is empty")
)

// Convert автоматически определяет тип входной строки (код Морзе или текст)
// и возвращает конвертированный результат.
func Convert(data string) (string, error) {
	data = strings.TrimSpace(data)
	if data == "" {
		return "", ErrEmptyInput
	}

	isMorse := data[0] == '.' || data[0] == '-'

	var result string
	if isMorse {
		result = morse.ToText(data)
	} else {
		result = morse.ToMorse(data)
	}

	if result == "" {
		return "", ErrConversionFailed
	}

	return result, nil
}
