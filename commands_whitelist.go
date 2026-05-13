package golem

import (
	"context"
	"strings"
)

// AddWhitelistUser adds a player to the whitelist.
func (c *Client) AddWhitelistUser(
	ctx context.Context,
	input AddWhitelistUserInput,
) (*Response[AddWhitelistUserResult], error) {
	return executeCommand(ctx, c.executor, addWhitelistUserSpec(), input)
}

// DisableWhitelist disables the whitelist.
func (c *Client) DisableWhitelist(ctx context.Context) (*Response[DisableWhitelistResult], error) {
	return executeCommand(ctx, c.executor, disableWhitelistSpec(), noInput{})
}

// EnableWhitelist enables the whitelist.
func (c *Client) EnableWhitelist(ctx context.Context) (*Response[EnableWhitelistResult], error) {
	return executeCommand(ctx, c.executor, enableWhitelistSpec(), noInput{})
}

// ListWhitelistUsers returns whitelisted players.
func (c *Client) ListWhitelistUsers(ctx context.Context) (*Response[ListWhitelistUsersResult], error) {
	return executeCommand(ctx, c.executor, listWhitelistUsersSpec(), noInput{})
}

// ReloadWhitelist reloads the whitelist from disk.
func (c *Client) ReloadWhitelist(ctx context.Context) (*Response[ReloadWhitelistResult], error) {
	return executeCommand(ctx, c.executor, reloadWhitelistSpec(), noInput{})
}

// RemoveWhitelistUser removes a player from the whitelist.
func (c *Client) RemoveWhitelistUser(
	ctx context.Context,
	input RemoveWhitelistUserInput,
) (*Response[RemoveWhitelistUserResult], error) {
	return executeCommand(ctx, c.executor, removeWhitelistUserSpec(), input)
}

func addWhitelistUserSpec() commandSpec[AddWhitelistUserInput, AddWhitelistUserResult] {
	return commandSpec[AddWhitelistUserInput, AddWhitelistUserResult]{
		build: func(input AddWhitelistUserInput) (string, error) {
			if err := requirePlayerName(input.Player); err != nil {
				return "", err
			}

			return strings.Join([]string{"whitelist", "add", input.Player}, " "), nil
		},
		parse: func(_ string, input AddWhitelistUserInput, _ string) (AddWhitelistUserResult, error) {
			return AddWhitelistUserResult(input), nil
		},
	}
}

func disableWhitelistSpec() commandSpec[noInput, DisableWhitelistResult] {
	return commandSpec[noInput, DisableWhitelistResult]{
		build: func(_ noInput) (string, error) {
			return "whitelist off", nil
		},
		parse: func(_ string, _ noInput, _ string) (DisableWhitelistResult, error) {
			return DisableWhitelistResult{}, nil
		},
	}
}

func enableWhitelistSpec() commandSpec[noInput, EnableWhitelistResult] {
	return commandSpec[noInput, EnableWhitelistResult]{
		build: func(_ noInput) (string, error) {
			return "whitelist on", nil
		},
		parse: func(_ string, _ noInput, _ string) (EnableWhitelistResult, error) {
			return EnableWhitelistResult{}, nil
		},
	}
}

func listWhitelistUsersSpec() commandSpec[noInput, ListWhitelistUsersResult] {
	return commandSpec[noInput, ListWhitelistUsersResult]{
		build: func(_ noInput) (string, error) {
			return "whitelist list", nil
		},
		parse: func(command string, _ noInput, raw string) (ListWhitelistUsersResult, error) {
			cleaned := cleanResponse(raw)
			players := normalizeCSV(parseCommandTail(cleaned))
			count, err := extractFirstInt(cleaned)
			if err != nil {
				switch {
				case len(players) > 0:
					count = len(players)
				case strings.Contains(strings.ToLower(cleaned), "no whitelisted players"):
					count = 0
				default:
					return ListWhitelistUsersResult{}, ParseError{Command: command, Raw: raw, Message: err.Error()}
				}
			}

			return ListWhitelistUsersResult{Players: players, PlayerCount: count}, nil
		},
	}
}

func reloadWhitelistSpec() commandSpec[noInput, ReloadWhitelistResult] {
	return commandSpec[noInput, ReloadWhitelistResult]{
		build: func(_ noInput) (string, error) {
			return "whitelist reload", nil
		},
		parse: func(_ string, _ noInput, _ string) (ReloadWhitelistResult, error) {
			return ReloadWhitelistResult{}, nil
		},
	}
}

func removeWhitelistUserSpec() commandSpec[RemoveWhitelistUserInput, RemoveWhitelistUserResult] {
	return commandSpec[RemoveWhitelistUserInput, RemoveWhitelistUserResult]{
		build: func(input RemoveWhitelistUserInput) (string, error) {
			if err := requirePlayerName(input.Player); err != nil {
				return "", err
			}

			return strings.Join([]string{"whitelist", "remove", input.Player}, " "), nil
		},
		parse: func(_ string, input RemoveWhitelistUserInput, _ string) (RemoveWhitelistUserResult, error) {
			return RemoveWhitelistUserResult(input), nil
		},
	}
}
