package golem

// AddWhitelistUserInput adds a player to the whitelist.
type AddWhitelistUserInput struct {
	Player string
}

// BanIPInput bans an IP address, optionally with a reason.
type BanIPInput struct {
	Address string
	Reason  string
}

// BanPlayerInput bans a player, optionally with a reason.
type BanPlayerInput struct {
	Player string
	Reason string
}

// BroadcastMessageInput broadcasts a chat message.
type BroadcastMessageInput struct {
	Message string
}

// DeopPlayerInput removes operator status from a player.
type DeopPlayerInput struct {
	Player string
}

// GetBooleanGameRuleInput queries a boolean game rule.
type GetBooleanGameRuleInput struct {
	Name string
}

// GetGameRuleInput queries a game rule.
type GetGameRuleInput struct {
	Name string
}

// GetIntegerGameRuleInput queries an integer game rule.
type GetIntegerGameRuleInput struct {
	Name string
}

// SetDefaultGameModeInput sets the default game mode.
type SetDefaultGameModeInput struct {
	Mode GameMode
}

// GetTimeInput selects the queried time counter.
type GetTimeInput struct {
	Mode TimeQueryMode
}

// KickPlayerInput kicks a player, optionally with a reason.
type KickPlayerInput struct {
	Player string
	Reason string
}

// ListBansInput filters the listed ban entries.
type ListBansInput struct {
	Type BanListType
}

// OpPlayerInput grants operator status to a player.
type OpPlayerInput struct {
	Player string
}

// PardonIPInput removes an IP ban.
type PardonIPInput struct {
	Address string
}

// PardonPlayerInput removes a player ban.
type PardonPlayerInput struct {
	Player string
}

// RemoveWhitelistUserInput removes a player from the whitelist.
type RemoveWhitelistUserInput struct {
	Player string
}

// SetDifficultyInput sets the current difficulty.
type SetDifficultyInput struct {
	Difficulty Difficulty
}

// SetBooleanGameRuleInput sets a boolean game rule value.
type SetBooleanGameRuleInput struct {
	Name  string
	Value bool
}

// SetGameRuleInput sets a game rule value.
type SetGameRuleInput struct {
	Name  string
	Value string
}

// SetIdleTimeoutInput sets the idle timeout in minutes.
type SetIdleTimeoutInput struct {
	Minutes int
}

// SetIntegerGameRuleInput sets an integer game rule value.
type SetIntegerGameRuleInput struct {
	Name  string
	Value int
}

// SetTimeInput sets the current time.
type SetTimeInput struct {
	Value TimeValue
}

// SetWeatherInput sets the current weather.
type SetWeatherInput struct {
	DurationSeconds int
	Weather         Weather
}

// SetWorldSpawnInput sets the world spawn position.
type SetWorldSpawnInput struct {
	AngleDegrees *float64
	Position     Position
}
