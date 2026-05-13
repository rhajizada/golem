package golem

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

const (
	commandGameRule         = "gamerule"
	commandDifficulty       = "difficulty"
	commandGameMode         = "gamemode"
	emptyValueMessage       = "must not be empty"
	nonNegativeValueMessage = "must be non-negative"
	unsupportedValueMessage = "unsupported value"
)

func appendOptional(parts []string, value string) []string {
	if value == "" {
		return parts
	}

	return append(parts, value)
}

func formatPosition(position Position) []string {
	return []string{formatInt(position.X), formatInt(position.Y), formatInt(position.Z)}
}

func cleanResponse(raw string) string {
	trimmed := strings.TrimSpace(raw)

	return strings.TrimSpace(stripFormatting(trimmed))
}

func extractFirstInt(raw string) (int, error) {
	value, err := extractFirstInt64(raw)
	if err != nil {
		return 0, err
	}

	return int(value), nil
}

func extractFirstInt64(raw string) (int64, error) {
	cleaned := cleanResponse(raw)
	token := scanNumericToken(cleaned)
	if token == "" {
		return 0, errors.New("no integer found")
	}

	value, err := strconv.ParseInt(token, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse integer: %w", err)
	}

	return value, nil
}

func scanNumericToken(raw string) string {
	runes := []rune(raw)
	for index, char := range runes {
		switch {
		case unicode.IsDigit(char):
			return consumeDigits(runes, index)
		case char == '-' && index+1 < len(runes) && unicode.IsDigit(runes[index+1]):
			return "-" + consumeDigits(runes, index+1)
		}
	}

	return ""
}

func consumeDigits(runes []rune, start int) string {
	builder := strings.Builder{}
	for index := start; index < len(runes); index++ {
		if !unicode.IsDigit(runes[index]) {
			break
		}

		builder.WriteRune(runes[index])
	}

	return builder.String()
}

func formatInt(value int) string {
	return strconv.Itoa(value)
}

func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func normalizeCSV(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}

	parts := strings.Split(trimmed, ",")
	players := make([]string, 0, len(parts))
	for _, part := range parts {
		player := strings.TrimSpace(part)
		if player == "" {
			continue
		}

		players = append(players, player)
	}

	if len(players) == 0 {
		return nil
	}

	return players
}

func parseCommandTail(raw string) string {
	cleaned := cleanResponse(raw)
	separator := strings.LastIndex(cleaned, ":")
	if separator == -1 {
		return cleaned
	}

	return strings.TrimSpace(cleaned[separator+1:])
}

func requirePlayerName(value string) error {
	if strings.TrimSpace(value) == "" {
		return ValidationError{Field: "player", Message: emptyValueMessage}
	}

	return nil
}

func requireValue(field string, value string) error {
	if strings.TrimSpace(value) == "" {
		return ValidationError{Field: field, Message: emptyValueMessage}
	}

	return nil
}

func stripFormatting(raw string) string {
	builder := strings.Builder{}
	runes := []rune(raw)
	for index := 0; index < len(runes); index++ {
		if runes[index] == '§' && index+1 < len(runes) {
			index++

			continue
		}

		builder.WriteRune(runes[index])
	}

	return builder.String()
}

func validateDifficulty(value Difficulty) error {
	switch value {
	case DifficultyEasy, DifficultyHard, DifficultyNormal, DifficultyPeaceful:
		return nil
	default:
		return ValidationError{Field: commandDifficulty, Message: unsupportedValueMessage}
	}
}

func validateBanListType(value BanListType) error {
	switch value {
	case BanListTypeIPs, BanListTypePlayers:
		return nil
	default:
		return ValidationError{Field: "type", Message: unsupportedValueMessage}
	}
}

func validateGameMode(value GameMode) error {
	switch value {
	case GameModeAdventure, GameModeCreative, GameModeSpectator, GameModeSurvival:
		return nil
	default:
		return ValidationError{Field: commandGameMode, Message: unsupportedValueMessage}
	}
}

func validateTimeQueryMode(value TimeQueryMode) error {
	switch value {
	case TimeQueryModeDay, TimeQueryModeDaytime, TimeQueryModeTime, TimeQueryModeGametime:
		return nil
	default:
		return ValidationError{Field: "mode", Message: unsupportedValueMessage}
	}
}

func validateWeather(value Weather) error {
	switch value {
	case WeatherClear, WeatherRain, WeatherThunder:
		return nil
	default:
		return ValidationError{Field: "weather", Message: unsupportedValueMessage}
	}
}
