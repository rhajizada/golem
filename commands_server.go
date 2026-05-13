package golem

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	listCommandParts          = 2
	listResponseCurrentIndex  = 2
	listResponseMaxIndex      = 7
	listResponseMinFieldCount = 8
)

// BanPlayer bans a player.
func (c *Client) BanPlayer(ctx context.Context, input BanPlayerInput) (*Response[BanPlayerResult], error) {
	return executeCommand(ctx, c.executor, banPlayerSpec(), input)
}

// BanIP bans an IP address.
func (c *Client) BanIP(ctx context.Context, input BanIPInput) (*Response[BanIPResult], error) {
	return executeCommand(ctx, c.executor, banIPSpec(), input)
}

// BroadcastMessage broadcasts a message to the server.
func (c *Client) BroadcastMessage(
	ctx context.Context,
	input BroadcastMessageInput,
) (*Response[BroadcastMessageResult], error) {
	return executeCommand(ctx, c.executor, broadcastMessageSpec(), input)
}

// DeopPlayer removes operator status from a player.
func (c *Client) DeopPlayer(ctx context.Context, input DeopPlayerInput) (*Response[DeopPlayerResult], error) {
	return executeCommand(ctx, c.executor, deopPlayerSpec(), input)
}

// GetVersion returns the server version string.
func (c *Client) GetVersion(ctx context.Context) (*Response[GetVersionResult], error) {
	return executeCommand(ctx, c.executor, getVersionSpec(), noInput{})
}

// KickPlayer kicks a player.
func (c *Client) KickPlayer(ctx context.Context, input KickPlayerInput) (*Response[KickPlayerResult], error) {
	return executeCommand(ctx, c.executor, kickPlayerSpec(), input)
}

// ListUsers returns online players.
func (c *Client) ListUsers(ctx context.Context) (*Response[ListUsersResult], error) {
	return executeCommand(ctx, c.executor, listUsersSpec(), noInput{})
}

// ListBans returns bans for the selected filter.
func (c *Client) ListBans(ctx context.Context, input ListBansInput) (*Response[ListBansResult], error) {
	return executeCommand(ctx, c.executor, listBansSpec(), input)
}

// OpPlayer grants operator status to a player.
func (c *Client) OpPlayer(ctx context.Context, input OpPlayerInput) (*Response[OpPlayerResult], error) {
	return executeCommand(ctx, c.executor, opPlayerSpec(), input)
}

// PardonPlayer removes a player ban.
func (c *Client) PardonPlayer(ctx context.Context, input PardonPlayerInput) (*Response[PardonPlayerResult], error) {
	return executeCommand(ctx, c.executor, pardonPlayerSpec(), input)
}

// PardonIP removes an IP ban.
func (c *Client) PardonIP(ctx context.Context, input PardonIPInput) (*Response[PardonIPResult], error) {
	return executeCommand(ctx, c.executor, pardonIPSpec(), input)
}

// SaveAll saves the world to disk.
func (c *Client) SaveAll(ctx context.Context) (*Response[SaveAllResult], error) {
	return executeCommand(ctx, c.executor, saveAllSpec(), noInput{})
}

// StopServer stops the server.
func (c *Client) StopServer(ctx context.Context) (*Response[StopServerResult], error) {
	return executeCommand(ctx, c.executor, stopServerSpec(), noInput{})
}

func banPlayerSpec() commandSpec[BanPlayerInput, BanPlayerResult] {
	return commandSpec[BanPlayerInput, BanPlayerResult]{
		build: func(input BanPlayerInput) (string, error) {
			if err := requirePlayerName(input.Player); err != nil {
				return "", err
			}

			parts := []string{"ban", input.Player}
			parts = appendOptional(parts, strings.TrimSpace(input.Reason))

			return strings.Join(parts, " "), nil
		},
		parse: func(_ string, input BanPlayerInput, _ string) (BanPlayerResult, error) {
			return BanPlayerResult{Player: input.Player}, nil
		},
	}
}

func banIPSpec() commandSpec[BanIPInput, BanIPResult] {
	return commandSpec[BanIPInput, BanIPResult]{
		build: func(input BanIPInput) (string, error) {
			if err := requireValue("address", input.Address); err != nil {
				return "", err
			}

			parts := []string{"ban-ip", input.Address}
			parts = appendOptional(parts, strings.TrimSpace(input.Reason))

			return strings.Join(parts, " "), nil
		},
		parse: func(_ string, input BanIPInput, _ string) (BanIPResult, error) {
			return BanIPResult{Address: input.Address}, nil
		},
	}
}

func broadcastMessageSpec() commandSpec[BroadcastMessageInput, BroadcastMessageResult] {
	return commandSpec[BroadcastMessageInput, BroadcastMessageResult]{
		build: func(input BroadcastMessageInput) (string, error) {
			message := strings.TrimSpace(input.Message)
			if message == "" {
				return "", ValidationError{Field: "message", Message: emptyValueMessage}
			}

			return strings.Join([]string{"say", message}, " "), nil
		},
		parse: func(_ string, input BroadcastMessageInput, _ string) (BroadcastMessageResult, error) {
			return BroadcastMessageResult(input), nil
		},
	}
}

func deopPlayerSpec() commandSpec[DeopPlayerInput, DeopPlayerResult] {
	return commandSpec[DeopPlayerInput, DeopPlayerResult]{
		build: func(input DeopPlayerInput) (string, error) {
			if err := requirePlayerName(input.Player); err != nil {
				return "", err
			}

			return strings.Join([]string{"deop", input.Player}, " "), nil
		},
		parse: func(_ string, input DeopPlayerInput, _ string) (DeopPlayerResult, error) {
			return DeopPlayerResult(input), nil
		},
	}
}

func getVersionSpec() commandSpec[noInput, GetVersionResult] {
	return commandSpec[noInput, GetVersionResult]{
		build: func(_ noInput) (string, error) {
			return "version", nil
		},
		parse: func(command string, _ noInput, raw string) (GetVersionResult, error) {
			version := cleanResponse(raw)
			if version == "" {
				return GetVersionResult{}, ParseError{Command: command, Raw: raw, Message: "empty version response"}
			}

			return GetVersionResult{Version: version}, nil
		},
	}
}

func kickPlayerSpec() commandSpec[KickPlayerInput, KickPlayerResult] {
	return commandSpec[KickPlayerInput, KickPlayerResult]{
		build: func(input KickPlayerInput) (string, error) {
			if err := requirePlayerName(input.Player); err != nil {
				return "", err
			}

			parts := []string{"kick", input.Player}
			parts = appendOptional(parts, strings.TrimSpace(input.Reason))

			return strings.Join(parts, " "), nil
		},
		parse: func(command string, input KickPlayerInput, raw string) (KickPlayerResult, error) {
			cleaned := cleanResponse(raw)
			lower := strings.ToLower(cleaned)
			if strings.Contains(lower, "can't find player") ||
				strings.Contains(lower, "could not be found") ||
				strings.Contains(lower, "no player was found") ||
				strings.Contains(lower, "not online") {
				return KickPlayerResult{}, CommandError{Command: command, Raw: raw, Message: cleaned}
			}

			return KickPlayerResult{Player: input.Player}, nil
		},
	}
}

func listUsersSpec() commandSpec[noInput, ListUsersResult] {
	return commandSpec[noInput, ListUsersResult]{
		build: func(_ noInput) (string, error) {
			return "list", nil
		},
		parse: func(command string, _ noInput, raw string) (ListUsersResult, error) {
			cleaned := cleanResponse(raw)
			parts := strings.SplitN(cleaned, ":", listCommandParts)
			numbers := parts[0]
			counts, err := parseListCounts(numbers)
			if err != nil {
				return ListUsersResult{}, ParseError{Command: command, Raw: raw, Message: err.Error()}
			}

			players := make([]string, 0)
			if len(parts) == listCommandParts {
				players = normalizeCSV(parts[1])
			}

			return ListUsersResult{
				MaxPlayers:  counts.max,
				Players:     players,
				PlayerCount: counts.current,
			}, nil
		},
	}
}

func listBansSpec() commandSpec[ListBansInput, ListBansResult] {
	return commandSpec[ListBansInput, ListBansResult]{
		build: func(input ListBansInput) (string, error) {
			if err := validateBanListType(input.Type); err != nil {
				return "", err
			}

			return strings.Join([]string{"banlist", string(input.Type)}, " "), nil
		},
		parse: func(command string, input ListBansInput, raw string) (ListBansResult, error) {
			cleaned := cleanResponse(raw)
			lower := strings.ToLower(cleaned)
			if strings.Contains(lower, "there are no") {
				return ListBansResult{Type: input.Type}, nil
			}

			details := parseBanEntries(cleaned)
			if len(details) == 0 {
				return ListBansResult{}, ParseError{Command: command, Raw: raw, Message: "ban entries not found"}
			}

			entries := make([]string, 0, len(details))
			for _, detail := range details {
				entries = append(entries, detail.Target)
			}

			return ListBansResult{Details: details, Entries: entries, Type: input.Type}, nil
		},
	}
}

func opPlayerSpec() commandSpec[OpPlayerInput, OpPlayerResult] {
	return commandSpec[OpPlayerInput, OpPlayerResult]{
		build: func(input OpPlayerInput) (string, error) {
			if err := requirePlayerName(input.Player); err != nil {
				return "", err
			}

			return strings.Join([]string{"op", input.Player}, " "), nil
		},
		parse: func(_ string, input OpPlayerInput, _ string) (OpPlayerResult, error) {
			return OpPlayerResult(input), nil
		},
	}
}

func pardonPlayerSpec() commandSpec[PardonPlayerInput, PardonPlayerResult] {
	return commandSpec[PardonPlayerInput, PardonPlayerResult]{
		build: func(input PardonPlayerInput) (string, error) {
			if err := requirePlayerName(input.Player); err != nil {
				return "", err
			}

			return strings.Join([]string{"pardon", input.Player}, " "), nil
		},
		parse: func(_ string, input PardonPlayerInput, _ string) (PardonPlayerResult, error) {
			return PardonPlayerResult(input), nil
		},
	}
}

func pardonIPSpec() commandSpec[PardonIPInput, PardonIPResult] {
	return commandSpec[PardonIPInput, PardonIPResult]{
		build: func(input PardonIPInput) (string, error) {
			if err := requireValue("address", input.Address); err != nil {
				return "", err
			}

			return strings.Join([]string{"pardon-ip", input.Address}, " "), nil
		},
		parse: func(_ string, input PardonIPInput, _ string) (PardonIPResult, error) {
			return PardonIPResult(input), nil
		},
	}
}

func parseBanEntries(raw string) []BanEntry {
	parts := strings.SplitN(raw, ":", listCommandParts)
	if len(parts) != listCommandParts {
		return nil
	}

	segments := strings.Split(parts[1], ",")
	entries := make([]BanEntry, 0, len(segments))
	for _, segment := range segments {
		detail, ok := parseBanEntry(strings.TrimSpace(segment))
		if !ok {
			continue
		}

		entries = append(entries, detail)
	}

	return entries
}

func parseBanEntry(raw string) (BanEntry, bool) {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return BanEntry{}, false
	}

	detail := BanEntry{Target: fields[0]}
	marker := " was banned by "
	prefix, remainder, found := strings.Cut(raw, marker)
	if !found {
		return detail, true
	}

	prefixFields := strings.Fields(prefix)
	if len(prefixFields) > 0 {
		detail.Target = prefixFields[0]
	}

	source, reason, found := strings.Cut(remainder, ":")
	if !found {
		detail.Source = strings.TrimSpace(remainder)

		return detail, true
	}

	detail.Source = strings.TrimSpace(source)
	detail.Reason = strings.TrimSpace(reason)

	return detail, true
}

func saveAllSpec() commandSpec[noInput, SaveAllResult] {
	return commandSpec[noInput, SaveAllResult]{
		build: func(_ noInput) (string, error) {
			return "save-all", nil
		},
		parse: func(_ string, _ noInput, _ string) (SaveAllResult, error) {
			return SaveAllResult{}, nil
		},
	}
}

func stopServerSpec() commandSpec[noInput, StopServerResult] {
	return commandSpec[noInput, StopServerResult]{
		build: func(_ noInput) (string, error) {
			return "stop", nil
		},
		parse: func(_ string, _ noInput, _ string) (StopServerResult, error) {
			return StopServerResult{}, nil
		},
	}
}

type listCounts struct {
	current int
	max     int
}

func parseListCounts(raw string) (listCounts, error) {
	fields := strings.Fields(raw)
	if len(fields) < listResponseMinFieldCount {
		return listCounts{}, errors.New("unexpected list response")
	}

	current, err := extractFirstInt(fields[listResponseCurrentIndex])
	if err != nil {
		return listCounts{}, fmt.Errorf("parse current players: %w", err)
	}

	maxPlayers, err := extractFirstInt(fields[listResponseMaxIndex])
	if err != nil {
		return listCounts{}, fmt.Errorf("parse max players: %w", err)
	}

	return listCounts{current: current, max: maxPlayers}, nil
}
