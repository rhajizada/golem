package golem

import (
	"context"
	"strconv"
	"strings"
)

// DisableAutoSave disables automatic world saves.
func (c *Client) DisableAutoSave(ctx context.Context) (*Response[DisableAutoSaveResult], error) {
	return executeCommand(ctx, c.executor, disableAutoSaveSpec(), noInput{})
}

// EnableAutoSave enables automatic world saves.
func (c *Client) EnableAutoSave(ctx context.Context) (*Response[EnableAutoSaveResult], error) {
	return executeCommand(ctx, c.executor, enableAutoSaveSpec(), noInput{})
}

// ReloadData reloads data packs, loot tables, and functions from disk.
func (c *Client) ReloadData(ctx context.Context) (*Response[ReloadDataResult], error) {
	return executeCommand(ctx, c.executor, reloadDataSpec(), noInput{})
}

// GetGameRule returns the current value of a game rule.
func (c *Client) GetGameRule(ctx context.Context, input GetGameRuleInput) (*Response[GetGameRuleResult], error) {
	return executeCommand(ctx, c.executor, getGameRuleSpec(), input)
}

// GetBooleanGameRule returns the current value of a boolean game rule.
func (c *Client) GetBooleanGameRule(
	ctx context.Context,
	input GetBooleanGameRuleInput,
) (*Response[GetBooleanGameRuleResult], error) {
	response, err := c.GetGameRule(ctx, GetGameRuleInput(input))
	if err != nil {
		return nil, err
	}

	value, parseErr := strconv.ParseBool(response.Data.Value)
	if parseErr != nil {
		return nil, ParseError{
			Command: response.Command,
			Raw:     response.Data.Value,
			Message: "boolean game rule value not found",
		}
	}

	return &Response[GetBooleanGameRuleResult]{
		Command: response.Command,
		Data: GetBooleanGameRuleResult{
			Name:  response.Data.Name,
			Value: value,
		},
	}, nil
}

// GetIntegerGameRule returns the current value of an integer game rule.
func (c *Client) GetIntegerGameRule(
	ctx context.Context,
	input GetIntegerGameRuleInput,
) (*Response[GetIntegerGameRuleResult], error) {
	response, err := c.GetGameRule(ctx, GetGameRuleInput(input))
	if err != nil {
		return nil, err
	}

	value, parseErr := strconv.Atoi(response.Data.Value)
	if parseErr != nil {
		return nil, ParseError{
			Command: response.Command,
			Raw:     response.Data.Value,
			Message: "integer game rule value not found",
		}
	}

	return &Response[GetIntegerGameRuleResult]{
		Command: response.Command,
		Data: GetIntegerGameRuleResult{
			Name:  response.Data.Name,
			Value: value,
		},
	}, nil
}

// SetDefaultGameMode sets the default game mode.
func (c *Client) SetDefaultGameMode(
	ctx context.Context,
	input SetDefaultGameModeInput,
) (*Response[SetDefaultGameModeResult], error) {
	return executeCommand(ctx, c.executor, setDefaultGameModeSpec(), input)
}

// SetIdleTimeout sets the idle timeout in minutes.
func (c *Client) SetIdleTimeout(
	ctx context.Context,
	input SetIdleTimeoutInput,
) (*Response[SetIdleTimeoutResult], error) {
	return executeCommand(ctx, c.executor, setIdleTimeoutSpec(), input)
}

// SetBooleanGameRule sets a boolean game rule value.
func (c *Client) SetBooleanGameRule(
	ctx context.Context,
	input SetBooleanGameRuleInput,
) (*Response[SetBooleanGameRuleResult], error) {
	response, err := c.SetGameRule(
		ctx,
		SetGameRuleInput{Name: input.Name, Value: strconv.FormatBool(input.Value)},
	)
	if err != nil {
		return nil, err
	}

	return &Response[SetBooleanGameRuleResult]{
		Command: response.Command,
		Data: SetBooleanGameRuleResult{
			Name:  response.Data.Name,
			Value: input.Value,
		},
	}, nil
}

// SetGameRule sets a game rule value.
func (c *Client) SetGameRule(ctx context.Context, input SetGameRuleInput) (*Response[SetGameRuleResult], error) {
	return executeCommand(ctx, c.executor, setGameRuleSpec(), input)
}

// SetIntegerGameRule sets an integer game rule value.
func (c *Client) SetIntegerGameRule(
	ctx context.Context,
	input SetIntegerGameRuleInput,
) (*Response[SetIntegerGameRuleResult], error) {
	response, err := c.SetGameRule(
		ctx,
		SetGameRuleInput{Name: input.Name, Value: formatInt(input.Value)},
	)
	if err != nil {
		return nil, err
	}

	return &Response[SetIntegerGameRuleResult]{
		Command: response.Command,
		Data: SetIntegerGameRuleResult{
			Name:  response.Data.Name,
			Value: input.Value,
		},
	}, nil
}

// SetWorldSpawn sets the world spawn position.
func (c *Client) SetWorldSpawn(ctx context.Context, input SetWorldSpawnInput) (*Response[SetWorldSpawnResult], error) {
	return executeCommand(ctx, c.executor, setWorldSpawnSpec(), input)
}

func disableAutoSaveSpec() commandSpec[noInput, DisableAutoSaveResult] {
	return commandSpec[noInput, DisableAutoSaveResult]{
		build: func(_ noInput) (string, error) {
			return "save-off", nil
		},
		parse: func(_ string, _ noInput, _ string) (DisableAutoSaveResult, error) {
			return DisableAutoSaveResult{}, nil
		},
	}
}

func enableAutoSaveSpec() commandSpec[noInput, EnableAutoSaveResult] {
	return commandSpec[noInput, EnableAutoSaveResult]{
		build: func(_ noInput) (string, error) {
			return "save-on", nil
		},
		parse: func(_ string, _ noInput, _ string) (EnableAutoSaveResult, error) {
			return EnableAutoSaveResult{}, nil
		},
	}
}

func reloadDataSpec() commandSpec[noInput, ReloadDataResult] {
	return commandSpec[noInput, ReloadDataResult]{
		build: func(_ noInput) (string, error) {
			return "reload", nil
		},
		parse: func(_ string, _ noInput, _ string) (ReloadDataResult, error) {
			return ReloadDataResult{}, nil
		},
	}
}

func getGameRuleSpec() commandSpec[GetGameRuleInput, GetGameRuleResult] {
	return commandSpec[GetGameRuleInput, GetGameRuleResult]{
		build: func(input GetGameRuleInput) (string, error) {
			if err := requireValue("name", input.Name); err != nil {
				return "", err
			}

			return strings.Join([]string{commandGameRule, input.Name}, " "), nil
		},
		parse: func(command string, input GetGameRuleInput, raw string) (GetGameRuleResult, error) {
			cleaned := cleanResponse(raw)
			value, ok := parseGameRuleValue(cleaned)
			if !ok {
				return GetGameRuleResult{}, ParseError{Command: command, Raw: raw, Message: "game rule value not found"}
			}

			return GetGameRuleResult{Name: input.Name, Value: value}, nil
		},
	}
}

func setDefaultGameModeSpec() commandSpec[SetDefaultGameModeInput, SetDefaultGameModeResult] {
	return commandSpec[SetDefaultGameModeInput, SetDefaultGameModeResult]{
		build: func(input SetDefaultGameModeInput) (string, error) {
			if err := validateGameMode(input.Mode); err != nil {
				return "", err
			}

			return strings.Join([]string{"defaultgamemode", string(input.Mode)}, " "), nil
		},
		parse: func(_ string, input SetDefaultGameModeInput, _ string) (SetDefaultGameModeResult, error) {
			return SetDefaultGameModeResult(input), nil
		},
	}
}

func setIdleTimeoutSpec() commandSpec[SetIdleTimeoutInput, SetIdleTimeoutResult] {
	return commandSpec[SetIdleTimeoutInput, SetIdleTimeoutResult]{
		build: func(input SetIdleTimeoutInput) (string, error) {
			if input.Minutes < 0 {
				return "", ValidationError{Field: "minutes", Message: nonNegativeValueMessage}
			}

			return strings.Join([]string{"setidletimeout", formatInt(input.Minutes)}, " "), nil
		},
		parse: func(_ string, input SetIdleTimeoutInput, _ string) (SetIdleTimeoutResult, error) {
			return SetIdleTimeoutResult(input), nil
		},
	}
}

func setGameRuleSpec() commandSpec[SetGameRuleInput, SetGameRuleResult] {
	return commandSpec[SetGameRuleInput, SetGameRuleResult]{
		build: func(input SetGameRuleInput) (string, error) {
			if err := requireValue("name", input.Name); err != nil {
				return "", err
			}

			if err := requireValue("value", input.Value); err != nil {
				return "", err
			}

			return strings.Join([]string{commandGameRule, input.Name, input.Value}, " "), nil
		},
		parse: func(_ string, input SetGameRuleInput, _ string) (SetGameRuleResult, error) {
			return SetGameRuleResult(input), nil
		},
	}
}

func setWorldSpawnSpec() commandSpec[SetWorldSpawnInput, SetWorldSpawnResult] {
	return commandSpec[SetWorldSpawnInput, SetWorldSpawnResult]{
		build: func(input SetWorldSpawnInput) (string, error) {
			parts := []string{"setworldspawn"}
			parts = append(parts, formatPosition(input.Position)...)
			if input.AngleDegrees != nil {
				parts = append(parts, formatFloat(*input.AngleDegrees))
			}

			return strings.Join(parts, " "), nil
		},
		parse: func(_ string, input SetWorldSpawnInput, _ string) (SetWorldSpawnResult, error) {
			return SetWorldSpawnResult(input), nil
		},
	}
}

func parseGameRuleValue(raw string) (string, bool) {
	separator := strings.LastIndex(raw, ":")
	if separator != -1 {
		value := strings.TrimSpace(raw[separator+1:])
		if value != "" {
			return value, true
		}
	}

	marker := " is "
	index := strings.LastIndex(raw, marker)
	if index == -1 {
		return "", false
	}

	value := strings.TrimSpace(raw[index+len(marker):])
	if value == "" {
		return "", false
	}

	return value, true
}
