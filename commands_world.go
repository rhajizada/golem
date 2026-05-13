package golem

import (
	"context"
	"errors"
	"strings"
)

// GetDifficulty returns the current difficulty.
func (c *Client) GetDifficulty(ctx context.Context) (*Response[GetDifficultyResult], error) {
	return executeCommand(ctx, c.executor, getDifficultySpec(), noInput{})
}

// GetSeed returns the world seed.
func (c *Client) GetSeed(ctx context.Context) (*Response[GetSeedResult], error) {
	return executeCommand(ctx, c.executor, getSeedSpec(), noInput{})
}

// GetTime returns a selected time counter.
func (c *Client) GetTime(ctx context.Context, input GetTimeInput) (*Response[GetTimeResult], error) {
	if err := validateTimeQueryMode(input.Mode); err != nil {
		return nil, err
	}

	variants := timeQueryVariants(input.Mode)
	var lastErr error
	for _, command := range variants {
		response, err := executeCommand(ctx, c.executor, getTimeSpec(command, input.Mode), input)
		if err == nil {
			return response, nil
		}

		if !shouldRetryTimeQuery(err) {
			return nil, err
		}

		lastErr = err
	}

	return nil, lastErr
}

// SetDifficulty sets the current difficulty.
func (c *Client) SetDifficulty(
	ctx context.Context,
	input SetDifficultyInput,
) (*Response[SetDifficultyResult], error) {
	return executeCommand(ctx, c.executor, setDifficultySpec(), input)
}

// SetTime sets the current time.
func (c *Client) SetTime(ctx context.Context, input SetTimeInput) (*Response[SetTimeResult], error) {
	return executeCommand(ctx, c.executor, setTimeSpec(), input)
}

// SetWeather sets the current weather.
func (c *Client) SetWeather(ctx context.Context, input SetWeatherInput) (*Response[SetWeatherResult], error) {
	return executeCommand(ctx, c.executor, setWeatherSpec(), input)
}

func getDifficultySpec() commandSpec[noInput, GetDifficultyResult] {
	return commandSpec[noInput, GetDifficultyResult]{
		build: func(_ noInput) (string, error) {
			return commandDifficulty, nil
		},
		parse: func(command string, _ noInput, raw string) (GetDifficultyResult, error) {
			cleaned := strings.ToLower(cleanResponse(raw))
			for _, difficulty := range []Difficulty{
				DifficultyPeaceful,
				DifficultyEasy,
				DifficultyNormal,
				DifficultyHard,
			} {
				if strings.Contains(cleaned, string(difficulty)) {
					return GetDifficultyResult{Difficulty: difficulty}, nil
				}
			}

			return GetDifficultyResult{}, ParseError{Command: command, Raw: raw, Message: "difficulty not found"}
		},
	}
}

func getSeedSpec() commandSpec[noInput, GetSeedResult] {
	return commandSpec[noInput, GetSeedResult]{
		build: func(_ noInput) (string, error) {
			return "seed", nil
		},
		parse: func(command string, _ noInput, raw string) (GetSeedResult, error) {
			seed, err := extractFirstInt64(raw)
			if err != nil {
				return GetSeedResult{}, ParseError{Command: command, Raw: raw, Message: err.Error()}
			}

			return GetSeedResult{Seed: seed}, nil
		},
	}
}

func getTimeSpec(command string, responseMode TimeQueryMode) commandSpec[GetTimeInput, GetTimeResult] {
	return commandSpec[GetTimeInput, GetTimeResult]{
		build: func(_ GetTimeInput) (string, error) {
			return command, nil
		},
		parse: func(command string, _ GetTimeInput, raw string) (GetTimeResult, error) {
			value, err := extractFirstInt(raw)
			if err != nil {
				return GetTimeResult{}, ParseError{Command: command, Raw: raw, Message: err.Error()}
			}

			return GetTimeResult{Mode: responseMode, Value: value}, nil
		},
	}
}

func shouldRetryTimeQuery(err error) bool {
	var parseErr ParseError
	if !errors.As(err, &parseErr) {
		return false
	}

	lower := strings.ToLower(cleanResponse(parseErr.Raw))
	return strings.Contains(lower, "unknown or incomplete command") ||
		strings.Contains(lower, "can't find element") ||
		strings.Contains(lower, "syntax error") ||
		parseErr.Message == "no integer found"
}

func timeQueryVariants(mode TimeQueryMode) []string {
	switch mode {
	case TimeQueryModeDay, TimeQueryModeGametime:
		return []string{
			strings.Join([]string{"time", "query", string(mode)}, " "),
			strings.Join([]string{"minecraft:time", "query", string(mode)}, " "),
		}
	case TimeQueryModeDaytime:
		return []string{
			"time query daytime",
			"time query time",
			"minecraft:time query daytime",
			"minecraft:time query time",
		}
	case TimeQueryModeTime:
		return []string{
			"time query time",
			"time query daytime",
			"minecraft:time query time",
			"minecraft:time query daytime",
		}
	}

	return nil
}

func setDifficultySpec() commandSpec[SetDifficultyInput, SetDifficultyResult] {
	return commandSpec[SetDifficultyInput, SetDifficultyResult]{
		build: func(input SetDifficultyInput) (string, error) {
			if err := validateDifficulty(input.Difficulty); err != nil {
				return "", err
			}

			return strings.Join([]string{commandDifficulty, string(input.Difficulty)}, " "), nil
		},
		parse: func(_ string, input SetDifficultyInput, _ string) (SetDifficultyResult, error) {
			return SetDifficultyResult(input), nil
		},
	}
}

func setTimeSpec() commandSpec[SetTimeInput, SetTimeResult] {
	return commandSpec[SetTimeInput, SetTimeResult]{
		build: func(input SetTimeInput) (string, error) {
			value, err := input.Value.commandText()
			if err != nil {
				return "", err
			}

			return strings.Join([]string{"time", "set", value}, " "), nil
		},
		parse: func(_ string, input SetTimeInput, _ string) (SetTimeResult, error) {
			value, err := input.Value.commandText()
			if err != nil {
				return SetTimeResult{}, err
			}

			return SetTimeResult{Value: value}, nil
		},
	}
}

func setWeatherSpec() commandSpec[SetWeatherInput, SetWeatherResult] {
	return commandSpec[SetWeatherInput, SetWeatherResult]{
		build: func(input SetWeatherInput) (string, error) {
			if err := validateWeather(input.Weather); err != nil {
				return "", err
			}

			if input.DurationSeconds < 0 {
				return "", ValidationError{Field: "durationSeconds", Message: nonNegativeValueMessage}
			}

			parts := []string{"weather", string(input.Weather)}
			if input.DurationSeconds > 0 {
				parts = append(parts, formatInt(input.DurationSeconds))
			}

			return strings.Join(parts, " "), nil
		},
		parse: func(_ string, input SetWeatherInput, _ string) (SetWeatherResult, error) {
			return SetWeatherResult(input), nil
		},
	}
}
