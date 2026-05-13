//go:build integration

package golem_test

import (
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/gorcon/rcon"
	"github.com/rhajizada/golem"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	defaultGameRuleName     = "advance_time"
	integerGameRuleName     = "respawn_radius"
	minecraftImage          = "itzg/minecraft-server:java25"
	minecraftReadyLog       = "Done"
	offlinePlayerName       = "OfflineAdminUser"
	pollInterval            = 2 * time.Second
	rconPassword            = "integration-secret"
	rconPort                = "25575/tcp"
	serverPort              = "25565/tcp"
	serverStartupTimeout    = 8 * time.Minute
	serverTestTimeout       = 12 * time.Minute
	testBroadcastMessage    = "integration-broadcast"
	testIPBanAddress        = "192.0.2.10"
	testKickReason          = "integration-kick"
	testMissingPlayerName   = "MissingPlayer"
	testWeatherDuration     = 15
	testWhitelistPlayerName = "WhitelistedUser"
)

type integrationServer struct {
	client      *golem.Client
	container   testcontainers.Container
	gameAddress string
	rconAddress string
}

type redialExecutor struct {
	address string
}

func TestMinecraftClientIntegration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), serverTestTimeout)
	defer cancel()

	testcontainers.SkipIfProviderIsNotHealthy(t)

	server := startMinecraftServer(t, ctx)
	testTimeCommands(t, ctx, server)
	testDifficultyCommands(t, ctx, server.client)
	testWhitelistCommands(t, ctx, server.client)
	testBanCommands(t, ctx, server.client)
	testStatelessCommands(t, ctx, server.client)
	testAdminCommands(t, ctx, server.client)
	testPlayerCommands(t, ctx, server)
	testStopServer(t, ctx, server)
}

func startMinecraftServer(t *testing.T, ctx context.Context) integrationServer {
	t.Helper()

	container, err := testcontainers.GenericContainer(
		ctx,
		testcontainers.GenericContainerRequest{
			ContainerRequest: testcontainers.ContainerRequest{
				Image: minecraftImage,
				Env: map[string]string{
					"EULA":                "TRUE",
					"ENABLE_RCON":         "true",
					"MAX_PLAYERS":         "4",
					"MEMORY":              "2G",
					"ONLINE_MODE":         "FALSE",
					"RCON_PASSWORD":       rconPassword,
					"TYPE":                "Vanilla",
					"VIEW_DISTANCE":       "6",
					"SIMULATION_DISTANCE": "4",
				},
				ExposedPorts: []string{rconPort, serverPort},
				WaitingFor: wait.ForAll(
					wait.ForListeningPort(rconPort),
					wait.ForListeningPort(serverPort),
					wait.ForLog(minecraftReadyLog).WithOccurrence(1),
				).WithStartupTimeoutDefault(serverStartupTimeout),
			},
			Started: true,
		},
	)
	require.NoError(t, err)

	host, err := container.Host(ctx)
	require.NoError(t, err)

	gameMappedPort, err := container.MappedPort(ctx, serverPort)
	require.NoError(t, err)

	rconMappedPort, err := container.MappedPort(ctx, rconPort)
	require.NoError(t, err)

	gameAddress := net.JoinHostPort(host, gameMappedPort.Port())
	rconAddress := net.JoinHostPort(host, rconMappedPort.Port())
	connectRCON(t, rconAddress)
	client, err := golem.NewClientWithExecutor(redialExecutor{address: rconAddress})
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = container.Terminate(context.Background())
	})

	return integrationServer{
		client:      client,
		container:   container,
		gameAddress: gameAddress,
		rconAddress: rconAddress,
	}
}

func (e redialExecutor) Execute(command string) (string, error) {
	conn, err := rcon.Dial(e.address, rconPassword)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = conn.Close()
	}()

	return conn.Execute(command)
}

func connectRCON(t *testing.T, address string) *rcon.Conn {
	t.Helper()

	deadline := time.Now().Add(serverStartupTimeout)
	for time.Now().Before(deadline) {
		conn, err := rcon.Dial(address, rconPassword)
		if err == nil {
			response, executeErr := conn.Execute("help")
			if executeErr == nil && strings.TrimSpace(response) != "" {
				return conn
			}

			_ = conn.Close()
		}

		time.Sleep(pollInterval)
	}

	t.Fatalf("timed out connecting to RCON at %s", address)

	return nil
}

func testDifficultyCommands(t *testing.T, ctx context.Context, client *golem.Client) {
	t.Helper()

	setResponse, err := client.SetDifficulty(
		ctx,
		golem.SetDifficultyInput{Difficulty: golem.DifficultyEasy},
	)
	require.NoError(t, err)
	require.Equal(t, golem.DifficultyEasy, setResponse.Data.Difficulty)

	getResponse, err := client.GetDifficulty(ctx)
	require.NoError(t, err)
	require.Equal(t, golem.DifficultyEasy, getResponse.Data.Difficulty)
}

func testPlayerCommands(t *testing.T, ctx context.Context, server integrationServer) {
	t.Helper()

	listResponse, err := server.client.ListUsers(ctx)
	require.NoError(t, err)
	require.Equal(t, 0, listResponse.Data.PlayerCount)
	require.Empty(t, listResponse.Data.Players)

	_, err = server.client.OpPlayer(ctx, golem.OpPlayerInput{Player: offlinePlayerName})
	require.NoError(t, err)

	_, err = server.client.DeopPlayer(ctx, golem.DeopPlayerInput{Player: offlinePlayerName})
	require.NoError(t, err)

	_, err = server.client.BanPlayer(ctx, golem.BanPlayerInput{Player: offlinePlayerName, Reason: testKickReason})
	require.NoError(t, err)

	playerBanListResponse, err := server.client.ListBans(ctx, golem.ListBansInput{Type: golem.BanListTypePlayers})
	require.NoError(t, err)
	require.True(t, contains(playerBanListResponse.Data.Entries, offlinePlayerName))

	_, err = server.client.PardonPlayer(ctx, golem.PardonPlayerInput{Player: offlinePlayerName})
	require.NoError(t, err)

	_, err = server.client.KickPlayer(
		ctx,
		golem.KickPlayerInput{Player: testMissingPlayerName, Reason: testKickReason},
	)
	require.Error(t, err)
	var commandErr golem.CommandError
	require.ErrorAs(t, err, &commandErr)
}

func testStatelessCommands(t *testing.T, ctx context.Context, client *golem.Client) {
	t.Helper()

	versionResponse, err := client.GetVersion(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, versionResponse.Data.Version)
	require.NotContains(t, strings.ToLower(versionResponse.Data.Version), "unknown")

	seedResponse, err := client.GetSeed(ctx)
	require.NoError(t, err)
	require.NotZero(t, seedResponse.Data.Seed)

	_, err = client.SetWeather(
		ctx,
		golem.SetWeatherInput{DurationSeconds: testWeatherDuration, Weather: golem.WeatherClear},
	)
	require.NoError(t, err)

	_, err = client.BroadcastMessage(
		ctx,
		golem.BroadcastMessageInput{Message: testBroadcastMessage},
	)
	require.NoError(t, err)

	_, err = client.SaveAll(ctx)
	require.NoError(t, err)
}

func testAdminCommands(t *testing.T, ctx context.Context, client *golem.Client) {
	t.Helper()

	setGameRuleResponse, err := client.SetGameRule(
		ctx,
		golem.SetGameRuleInput{Name: defaultGameRuleName, Value: "false"},
	)
	require.NoError(t, err)
	require.Equal(t, "false", setGameRuleResponse.Data.Value)

	getGameRuleResponse, err := client.GetGameRule(
		ctx,
		golem.GetGameRuleInput{Name: defaultGameRuleName},
	)
	require.NoError(t, err)
	require.Equal(t, defaultGameRuleName, getGameRuleResponse.Data.Name)
	require.Equal(t, "false", getGameRuleResponse.Data.Value)

	setBooleanGameRuleResponse, err := client.SetBooleanGameRule(
		ctx,
		golem.SetBooleanGameRuleInput{Name: defaultGameRuleName, Value: true},
	)
	require.NoError(t, err)
	require.True(t, setBooleanGameRuleResponse.Data.Value)

	getBooleanGameRuleResponse, err := client.GetBooleanGameRule(
		ctx,
		golem.GetBooleanGameRuleInput{Name: defaultGameRuleName},
	)
	require.NoError(t, err)
	require.True(t, getBooleanGameRuleResponse.Data.Value)

	setIntegerGameRuleResponse, err := client.SetIntegerGameRule(
		ctx,
		golem.SetIntegerGameRuleInput{Name: integerGameRuleName, Value: 5},
	)
	require.NoError(t, err)
	require.Equal(t, 5, setIntegerGameRuleResponse.Data.Value)

	getIntegerGameRuleResponse, err := client.GetIntegerGameRule(
		ctx,
		golem.GetIntegerGameRuleInput{Name: integerGameRuleName},
	)
	require.NoError(t, err)
	require.Equal(t, 5, getIntegerGameRuleResponse.Data.Value)

	defaultModeResponse, err := client.SetDefaultGameMode(
		ctx,
		golem.SetDefaultGameModeInput{Mode: golem.GameModeCreative},
	)
	require.NoError(t, err)
	require.Equal(t, golem.GameModeCreative, defaultModeResponse.Data.Mode)

	idleTimeoutResponse, err := client.SetIdleTimeout(
		ctx,
		golem.SetIdleTimeoutInput{Minutes: 5},
	)
	require.NoError(t, err)
	require.Equal(t, 5, idleTimeoutResponse.Data.Minutes)

	spawnResponse, err := client.SetWorldSpawn(
		ctx,
		golem.SetWorldSpawnInput{Position: golem.Position{X: 12, Y: 70, Z: -4}},
	)
	require.NoError(t, err)
	require.Equal(t, 12, spawnResponse.Data.Position.X)
	require.Equal(t, 70, spawnResponse.Data.Position.Y)
	require.Equal(t, -4, spawnResponse.Data.Position.Z)

	angle := 90.0
	spawnWithAngleResponse, err := client.SetWorldSpawn(
		ctx,
		golem.SetWorldSpawnInput{
			AngleDegrees: &angle,
			Position:     golem.Position{X: 12, Y: 70, Z: -4},
		},
	)
	require.NoError(t, err)
	require.NotNil(t, spawnWithAngleResponse.Data.AngleDegrees)
	require.Equal(t, 90.0, *spawnWithAngleResponse.Data.AngleDegrees)

	_, err = client.DisableAutoSave(ctx)
	require.NoError(t, err)

	_, err = client.EnableAutoSave(ctx)
	require.NoError(t, err)

	_, err = client.ReloadData(ctx)
	require.NoError(t, err)
}

func testBanCommands(t *testing.T, ctx context.Context, client *golem.Client) {
	t.Helper()

	_, err := client.BanIP(
		ctx,
		golem.BanIPInput{Address: testIPBanAddress, Reason: testKickReason},
	)
	require.NoError(t, err)

	ipBanListResponse, err := client.ListBans(ctx, golem.ListBansInput{Type: golem.BanListTypeIPs})
	require.NoError(t, err)
	require.True(t, contains(ipBanListResponse.Data.Entries, testIPBanAddress))
	require.NotEmpty(t, ipBanListResponse.Data.Details)
	require.Equal(t, testIPBanAddress, ipBanListResponse.Data.Details[0].Target)

	_, err = client.PardonIP(ctx, golem.PardonIPInput{Address: testIPBanAddress})
	require.NoError(t, err)
}

func testStopServer(t *testing.T, ctx context.Context, server integrationServer) {
	t.Helper()

	_, err := server.client.StopServer(ctx)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		state, stateErr := server.container.State(ctx)
		if stateErr != nil {
			return false
		}

		return !state.Running
	}, 2*time.Minute, pollInterval)
}

func testTimeCommands(t *testing.T, ctx context.Context, server integrationServer) {
	t.Helper()

	timeValue, err := golem.NewTimeTickValue(6000)
	require.NoError(t, err)

	setResponse, err := server.client.SetTime(ctx, golem.SetTimeInput{Value: timeValue})
	require.NoError(t, err)
	require.Equal(t, "6000", setResponse.Data.Value)

	getResponse, err := server.client.GetTime(ctx, golem.GetTimeInput{Mode: golem.TimeQueryModeDaytime})
	if err != nil {
		require.FailNowf(
			t,
			"GetTime failed",
			"query daytime response: %q, query time response: %q, error: %v",
			mustExecute(t, server.rconAddress, "time query daytime"),
			mustExecute(t, server.rconAddress, "time query time"),
			err,
		)
	}
	require.GreaterOrEqual(t, getResponse.Data.Value, 0)
	require.Less(t, getResponse.Data.Value, 24000)
	responseMode := getResponse.Data.Mode
	require.Equal(t, golem.TimeQueryModeDaytime, responseMode)
}

func testWhitelistCommands(t *testing.T, ctx context.Context, client *golem.Client) {
	t.Helper()

	_, err := client.EnableWhitelist(ctx)
	require.NoError(t, err)

	_, err = client.AddWhitelistUser(
		ctx,
		golem.AddWhitelistUserInput{Player: testWhitelistPlayerName},
	)
	require.NoError(t, err)

	listResponse, err := client.ListWhitelistUsers(ctx)
	require.NoError(t, err)
	require.True(t, contains(listResponse.Data.Players, testWhitelistPlayerName))

	_, err = client.ReloadWhitelist(ctx)
	require.NoError(t, err)

	_, err = client.RemoveWhitelistUser(
		ctx,
		golem.RemoveWhitelistUserInput{Player: testWhitelistPlayerName},
	)
	require.NoError(t, err)

	updatedListResponse, err := client.ListWhitelistUsers(ctx)
	require.NoError(t, err)
	require.False(t, contains(updatedListResponse.Data.Players, testWhitelistPlayerName))

	_, err = client.DisableWhitelist(ctx)
	require.NoError(t, err)
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if strings.EqualFold(value, target) {
			return true
		}
	}

	return false
}

func mustExecute(t *testing.T, address string, command string) string {
	t.Helper()

	response, err := redialExecutor{address: address}.Execute(command)
	if err != nil {
		return fmt.Sprintf("execute error: %v", err)
	}

	return response
}
