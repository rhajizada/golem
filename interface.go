package golem

import "context"

// MinecraftClient defines the stable v1 Minecraft command surface.
type MinecraftClient interface {
	AddWhitelistUser(ctx context.Context, input AddWhitelistUserInput) (*Response[AddWhitelistUserResult], error)
	BanIP(ctx context.Context, input BanIPInput) (*Response[BanIPResult], error)
	BanPlayer(ctx context.Context, input BanPlayerInput) (*Response[BanPlayerResult], error)
	BroadcastMessage(
		ctx context.Context,
		input BroadcastMessageInput,
	) (*Response[BroadcastMessageResult], error)
	DeopPlayer(ctx context.Context, input DeopPlayerInput) (*Response[DeopPlayerResult], error)
	DisableAutoSave(ctx context.Context) (*Response[DisableAutoSaveResult], error)
	DisableWhitelist(ctx context.Context) (*Response[DisableWhitelistResult], error)
	EnableAutoSave(ctx context.Context) (*Response[EnableAutoSaveResult], error)
	EnableWhitelist(ctx context.Context) (*Response[EnableWhitelistResult], error)
	GetBooleanGameRule(
		ctx context.Context,
		input GetBooleanGameRuleInput,
	) (*Response[GetBooleanGameRuleResult], error)
	GetDifficulty(ctx context.Context) (*Response[GetDifficultyResult], error)
	GetGameRule(ctx context.Context, input GetGameRuleInput) (*Response[GetGameRuleResult], error)
	GetIntegerGameRule(
		ctx context.Context,
		input GetIntegerGameRuleInput,
	) (*Response[GetIntegerGameRuleResult], error)
	GetSeed(ctx context.Context) (*Response[GetSeedResult], error)
	GetTime(ctx context.Context, input GetTimeInput) (*Response[GetTimeResult], error)
	GetVersion(ctx context.Context) (*Response[GetVersionResult], error)
	KickPlayer(ctx context.Context, input KickPlayerInput) (*Response[KickPlayerResult], error)
	ListBans(ctx context.Context, input ListBansInput) (*Response[ListBansResult], error)
	ListUsers(ctx context.Context) (*Response[ListUsersResult], error)
	ListWhitelistUsers(ctx context.Context) (*Response[ListWhitelistUsersResult], error)
	OpPlayer(ctx context.Context, input OpPlayerInput) (*Response[OpPlayerResult], error)
	PardonIP(ctx context.Context, input PardonIPInput) (*Response[PardonIPResult], error)
	PardonPlayer(ctx context.Context, input PardonPlayerInput) (*Response[PardonPlayerResult], error)
	ReloadData(ctx context.Context) (*Response[ReloadDataResult], error)
	ReloadWhitelist(ctx context.Context) (*Response[ReloadWhitelistResult], error)
	RemoveWhitelistUser(
		ctx context.Context,
		input RemoveWhitelistUserInput,
	) (*Response[RemoveWhitelistUserResult], error)
	SaveAll(ctx context.Context) (*Response[SaveAllResult], error)
	SetBooleanGameRule(
		ctx context.Context,
		input SetBooleanGameRuleInput,
	) (*Response[SetBooleanGameRuleResult], error)
	SetGameRule(ctx context.Context, input SetGameRuleInput) (*Response[SetGameRuleResult], error)
	SetDefaultGameMode(
		ctx context.Context,
		input SetDefaultGameModeInput,
	) (*Response[SetDefaultGameModeResult], error)
	SetDifficulty(
		ctx context.Context,
		input SetDifficultyInput,
	) (*Response[SetDifficultyResult], error)
	SetIdleTimeout(
		ctx context.Context,
		input SetIdleTimeoutInput,
	) (*Response[SetIdleTimeoutResult], error)
	SetIntegerGameRule(
		ctx context.Context,
		input SetIntegerGameRuleInput,
	) (*Response[SetIntegerGameRuleResult], error)
	SetTime(ctx context.Context, input SetTimeInput) (*Response[SetTimeResult], error)
	SetWeather(ctx context.Context, input SetWeatherInput) (*Response[SetWeatherResult], error)
	SetWorldSpawn(ctx context.Context, input SetWorldSpawnInput) (*Response[SetWorldSpawnResult], error)
	StopServer(ctx context.Context) (*Response[StopServerResult], error)
}
