package golem_test

import (
	"context"
	"testing"

	"github.com/rhajizada/golem"
	"github.com/stretchr/testify/require"
)

type fakeExecutor struct {
	commands  []string
	errors    map[string]error
	responses map[string]string
}

func newFakeExecutor(responses map[string]string) *fakeExecutor {
	return &fakeExecutor{responses: responses}
}

func (f *fakeExecutor) Execute(command string) (string, error) {
	f.commands = append(f.commands, command)
	if err, ok := f.errors[command]; ok {
		return "", err
	}

	return f.responses[command], nil
}

func TestListUsers(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"list": "There are 2 of a max of 20 players online: Steve, Alex",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	response, err := client.ListUsers(context.Background())
	require.NoError(t, err)
	require.Equal(t, "list", response.Command)
	require.Equal(t, 2, response.Data.PlayerCount)
	require.Equal(t, 20, response.Data.MaxPlayers)
	require.Equal(t, []string{"Steve", "Alex"}, response.Data.Players)
	require.Equal(t, []string{"list"}, executor.commands)
}

func TestGetTime(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"time query time": "The time is 6000",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	response, err := client.GetTime(
		context.Background(),
		golem.GetTimeInput{Mode: golem.TimeQueryModeTime},
	)
	require.NoError(t, err)
	require.Equal(t, 6000, response.Data.Value)
	require.Equal(t, golem.TimeQueryModeTime, response.Data.Mode)
	require.Equal(t, []string{"time query time"}, executor.commands)
}

func TestGetTimeFallsBackToAlternateSyntax(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"time query daytime": "unknown or incomplete command, see below for error\ndaytime<--[HERE]",
		"time query time":    "The time is 6000",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	response, err := client.GetTime(
		context.Background(),
		golem.GetTimeInput{Mode: golem.TimeQueryModeDaytime},
	)
	require.NoError(t, err)
	require.Equal(t, 6000, response.Data.Value)
	require.Equal(t, golem.TimeQueryModeDaytime, response.Data.Mode)
	require.Equal(t, "time query time", response.Command)
	require.Equal(
		t,
		[]string{"time query daytime", "time query time"},
		executor.commands,
	)
}

func TestKickPlayerReturnsCommandError(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"kick MissingPlayer reason": "Can't find player MissingPlayer",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	_, err = client.KickPlayer(
		context.Background(),
		golem.KickPlayerInput{Player: "MissingPlayer", Reason: "reason"},
	)
	require.Error(t, err)
	var commandErr golem.CommandError
	require.ErrorAs(t, err, &commandErr)
	require.Contains(t, commandErr.Raw, "MissingPlayer")
}

func TestNewClientWithExecutorNil(t *testing.T) {
	t.Parallel()

	_, err := golem.NewClientWithExecutor(nil)
	require.Error(t, err)
	var validationErr *golem.ValidationError
	require.NotErrorAs(t, err, &validationErr)
}

func TestNewTimeTickValueRejectsNegative(t *testing.T) {
	t.Parallel()

	_, err := golem.NewTimeTickValue(-1)
	require.Error(t, err)
	var validationErr golem.ValidationError
	require.ErrorAs(t, err, &validationErr)
	require.Equal(t, "ticks", validationErr.Field)
}

func TestNewTimePresetValueBuildsSetTimeCommand(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"time set noon": "Set the time to 6000",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	response, err := client.SetTime(
		context.Background(),
		golem.SetTimeInput{Value: golem.NewTimePresetValue(golem.TimePresetNoon)},
	)
	require.NoError(t, err)
	require.Equal(t, "time set noon", response.Command)
	require.Equal(t, "noon", response.Data.Value)
}

func TestSetWeatherValidation(t *testing.T) {
	t.Parallel()

	client, err := golem.NewClientWithExecutor(newFakeExecutor(nil))
	require.NoError(t, err)

	_, err = client.SetWeather(
		context.Background(),
		golem.SetWeatherInput{DurationSeconds: -1, Weather: golem.WeatherRain},
	)
	require.Error(t, err)
	var validationErr golem.ValidationError
	require.ErrorAs(t, err, &validationErr)
}

func TestSetDefaultGameModeBuildsCommand(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"defaultgamemode creative": "The default game mode is now Creative",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	response, err := client.SetDefaultGameMode(
		context.Background(),
		golem.SetDefaultGameModeInput{Mode: golem.GameModeCreative},
	)
	require.NoError(t, err)
	require.Equal(t, "defaultgamemode creative", response.Command)
	require.Equal(t, golem.GameModeCreative, response.Data.Mode)
}

func TestSetDefaultGameModeValidation(t *testing.T) {
	t.Parallel()

	client, err := golem.NewClientWithExecutor(newFakeExecutor(nil))
	require.NoError(t, err)

	_, err = client.SetDefaultGameMode(
		context.Background(),
		golem.SetDefaultGameModeInput{Mode: golem.GameMode("builder")},
	)
	require.Error(t, err)
	var validationErr golem.ValidationError
	require.ErrorAs(t, err, &validationErr)
	require.Equal(t, "gamemode", validationErr.Field)
}

func TestSetIdleTimeoutBuildsCommand(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"setidletimeout 5": "Set the idle timeout to 5 minutes",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	response, err := client.SetIdleTimeout(
		context.Background(),
		golem.SetIdleTimeoutInput{Minutes: 5},
	)
	require.NoError(t, err)
	require.Equal(t, "setidletimeout 5", response.Command)
	require.Equal(t, 5, response.Data.Minutes)
}

func TestSetIdleTimeoutValidation(t *testing.T) {
	t.Parallel()

	client, err := golem.NewClientWithExecutor(newFakeExecutor(nil))
	require.NoError(t, err)

	_, err = client.SetIdleTimeout(
		context.Background(),
		golem.SetIdleTimeoutInput{Minutes: -1},
	)
	require.Error(t, err)
	var validationErr golem.ValidationError
	require.ErrorAs(t, err, &validationErr)
	require.Equal(t, "minutes", validationErr.Field)
}

func TestAdministrativeToggleCommands(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"reload":   "Reload complete",
		"save-off": "Automatic saving is now disabled",
		"save-on":  "Automatic saving is now enabled",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	_, err = client.ReloadData(context.Background())
	require.NoError(t, err)

	_, err = client.DisableAutoSave(context.Background())
	require.NoError(t, err)

	_, err = client.EnableAutoSave(context.Background())
	require.NoError(t, err)

	require.Equal(t, []string{"reload", "save-off", "save-on"}, executor.commands)
}

func TestGameRuleCommands(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"gamerule doDaylightCycle":       "The value of game rule doDaylightCycle is true",
		"gamerule doDaylightCycle false": "Game rule doDaylightCycle is now set to false",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	getResponse, err := client.GetGameRule(
		context.Background(),
		golem.GetGameRuleInput{Name: "doDaylightCycle"},
	)
	require.NoError(t, err)
	require.Equal(t, "true", getResponse.Data.Value)

	setResponse, err := client.SetGameRule(
		context.Background(),
		golem.SetGameRuleInput{Name: "doDaylightCycle", Value: "false"},
	)
	require.NoError(t, err)
	require.Equal(t, "false", setResponse.Data.Value)
	assertedCommands := []string{"gamerule doDaylightCycle", "gamerule doDaylightCycle false"}
	require.Equal(t, assertedCommands, executor.commands)
}

func TestTypedGameRuleCommands(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"gamerule advance_time":      "Gamerule advance_time is currently set to: false",
		"gamerule advance_time true": "Gamerule advance_time is now set to: true",
		"gamerule respawn_radius":    "Gamerule respawn_radius is currently set to: 5",
		"gamerule respawn_radius 8":  "Gamerule respawn_radius is now set to: 8",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	boolGetResponse, err := client.GetBooleanGameRule(
		context.Background(),
		golem.GetBooleanGameRuleInput{Name: "advance_time"},
	)
	require.NoError(t, err)
	require.False(t, boolGetResponse.Data.Value)

	boolSetResponse, err := client.SetBooleanGameRule(
		context.Background(),
		golem.SetBooleanGameRuleInput{Name: "advance_time", Value: true},
	)
	require.NoError(t, err)
	require.True(t, boolSetResponse.Data.Value)

	intGetResponse, err := client.GetIntegerGameRule(
		context.Background(),
		golem.GetIntegerGameRuleInput{Name: "respawn_radius"},
	)
	require.NoError(t, err)
	require.Equal(t, 5, intGetResponse.Data.Value)

	intSetResponse, err := client.SetIntegerGameRule(
		context.Background(),
		golem.SetIntegerGameRuleInput{Name: "respawn_radius", Value: 8},
	)
	require.NoError(t, err)
	require.Equal(t, 8, intSetResponse.Data.Value)
}

func TestBanListAndIPCommands(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"banlist ips":          "There are 1 ban(s):192.0.2.10 was banned by Rcon: integration-kick",
		"ban-ip 192.0.2.10":    "Banned IP address 192.0.2.10",
		"pardon-ip 192.0.2.10": "Unbanned IP address 192.0.2.10",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	listResponse, err := client.ListBans(
		context.Background(),
		golem.ListBansInput{Type: golem.BanListTypeIPs},
	)
	require.NoError(t, err)
	require.Equal(t, []string{"192.0.2.10"}, listResponse.Data.Entries)
	require.Len(t, listResponse.Data.Details, 1)
	require.Equal(t, "192.0.2.10", listResponse.Data.Details[0].Target)
	require.Equal(t, "Rcon", listResponse.Data.Details[0].Source)
	require.Equal(t, "integration-kick", listResponse.Data.Details[0].Reason)

	banResponse, err := client.BanIP(
		context.Background(),
		golem.BanIPInput{Address: "192.0.2.10"},
	)
	require.NoError(t, err)
	require.Equal(t, "192.0.2.10", banResponse.Data.Address)

	pardonResponse, err := client.PardonIP(
		context.Background(),
		golem.PardonIPInput{Address: "192.0.2.10"},
	)
	require.NoError(t, err)
	require.Equal(t, "192.0.2.10", pardonResponse.Data.Address)
}

func TestListBansNoEntries(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"banlist players": "There are no bans",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	response, err := client.ListBans(
		context.Background(),
		golem.ListBansInput{Type: golem.BanListTypePlayers},
	)
	require.NoError(t, err)
	require.Empty(t, response.Data.Entries)
	require.Empty(t, response.Data.Details)
}

func TestSetWorldSpawnBuildsCommand(t *testing.T) {
	t.Parallel()

	executor := newFakeExecutor(map[string]string{
		"setworldspawn 10 64 -5": "Set the world spawn point to 10, 64, -5",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	response, err := client.SetWorldSpawn(
		context.Background(),
		golem.SetWorldSpawnInput{Position: golem.Position{X: 10, Y: 64, Z: -5}},
	)
	require.NoError(t, err)
	require.Equal(t, 10, response.Data.Position.X)
	require.Equal(t, 64, response.Data.Position.Y)
	require.Equal(t, -5, response.Data.Position.Z)
}

func TestSetWorldSpawnBuildsCommandWithAngle(t *testing.T) {
	t.Parallel()

	angle := 90.5
	executor := newFakeExecutor(map[string]string{
		"setworldspawn 10 64 -5 90.5": "Set the world spawn point",
	})

	client, err := golem.NewClientWithExecutor(executor)
	require.NoError(t, err)

	response, err := client.SetWorldSpawn(
		context.Background(),
		golem.SetWorldSpawnInput{
			AngleDegrees: &angle,
			Position:     golem.Position{X: 10, Y: 64, Z: -5},
		},
	)
	require.NoError(t, err)
	require.Equal(t, "setworldspawn 10 64 -5 90.5", response.Command)
	require.NotNil(t, response.Data.AngleDegrees)
	require.InDelta(t, 90.5, *response.Data.AngleDegrees, 0.0001)
}
