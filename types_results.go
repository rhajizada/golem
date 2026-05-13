package golem

// AddWhitelistUserResult reports the added player.
type AddWhitelistUserResult struct {
	Player string
}

// BanIPResult reports the banned IP address.
type BanIPResult struct {
	Address string
}

// BanPlayerResult reports the banned player.
type BanPlayerResult struct {
	Player string
}

// BroadcastMessageResult reports the broadcast message.
type BroadcastMessageResult struct {
	Message string
}

// DeopPlayerResult reports the affected player.
type DeopPlayerResult struct {
	Player string
}

// DisableAutoSaveResult reports automatic save disable completion.
type DisableAutoSaveResult struct{}

// DisableWhitelistResult reports whitelist disable completion.
type DisableWhitelistResult struct{}

// EnableAutoSaveResult reports automatic save enable completion.
type EnableAutoSaveResult struct{}

// EnableWhitelistResult reports whitelist enable completion.
type EnableWhitelistResult struct{}

// GetBooleanGameRuleResult contains a queried boolean game rule value.
type GetBooleanGameRuleResult struct {
	Name  string
	Value bool
}

// GetDifficultyResult contains the current difficulty.
type GetDifficultyResult struct {
	Difficulty Difficulty
}

// GetGameRuleResult contains the queried game rule value.
type GetGameRuleResult struct {
	Name  string
	Value string
}

// GetIntegerGameRuleResult contains a queried integer game rule value.
type GetIntegerGameRuleResult struct {
	Name  string
	Value int
}

// GetSeedResult contains the current world seed.
type GetSeedResult struct {
	Seed int64
}

// GetTimeResult contains the queried time value.
type GetTimeResult struct {
	Mode  TimeQueryMode
	Value int
}

// GetVersionResult contains the server version string.
type GetVersionResult struct {
	Version string
}

// KickPlayerResult reports the kicked player.
type KickPlayerResult struct {
	Player string
}

// BanEntry describes a single ban list entry.
type BanEntry struct {
	Reason string
	Source string
	Target string
}

// ListBansResult contains ban entries for a selected filter.
type ListBansResult struct {
	Details []BanEntry
	Entries []string
	Type    BanListType
}

// ListUsersResult contains currently connected players.
type ListUsersResult struct {
	MaxPlayers  int
	Players     []string
	PlayerCount int
}

// ListWhitelistUsersResult contains whitelisted players.
type ListWhitelistUsersResult struct {
	Players     []string
	PlayerCount int
}

// OpPlayerResult reports the affected player.
type OpPlayerResult struct {
	Player string
}

// PardonIPResult reports the unbanned IP address.
type PardonIPResult struct {
	Address string
}

// PardonPlayerResult reports the affected player.
type PardonPlayerResult struct {
	Player string
}

// ReloadDataResult reports data reload completion.
type ReloadDataResult struct{}

// ReloadWhitelistResult reports whitelist reload completion.
type ReloadWhitelistResult struct{}

// RemoveWhitelistUserResult reports the removed player.
type RemoveWhitelistUserResult struct {
	Player string
}

// SaveAllResult reports save completion.
type SaveAllResult struct{}

// SetBooleanGameRuleResult reports the applied boolean game rule value.
type SetBooleanGameRuleResult struct {
	Name  string
	Value bool
}

// SetGameRuleResult reports the applied game rule value.
type SetGameRuleResult struct {
	Name  string
	Value string
}

// SetDefaultGameModeResult reports the applied default game mode.
type SetDefaultGameModeResult struct {
	Mode GameMode
}

// SetDifficultyResult reports the applied difficulty.
type SetDifficultyResult struct {
	Difficulty Difficulty
}

// SetIdleTimeoutResult reports the applied idle timeout.
type SetIdleTimeoutResult struct {
	Minutes int
}

// SetIntegerGameRuleResult reports the applied integer game rule value.
type SetIntegerGameRuleResult struct {
	Name  string
	Value int
}

// SetTimeResult reports the applied time value.
type SetTimeResult struct {
	Value string
}

// SetWeatherResult reports the applied weather.
type SetWeatherResult struct {
	DurationSeconds int
	Weather         Weather
}

// SetWorldSpawnResult reports the applied world spawn position.
type SetWorldSpawnResult struct {
	AngleDegrees *float64
	Position     Position
}

// StopServerResult reports stop command submission.
type StopServerResult struct{}
