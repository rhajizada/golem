package golem

// Difficulty represents a Minecraft difficulty value.
type Difficulty string

const (
	DifficultyEasy     Difficulty = "easy"
	DifficultyHard     Difficulty = "hard"
	DifficultyNormal   Difficulty = "normal"
	DifficultyPeaceful Difficulty = "peaceful"
)

// GameMode represents a Minecraft game mode value.
type GameMode string

const (
	GameModeAdventure GameMode = "adventure"
	GameModeCreative  GameMode = "creative"
	GameModeSpectator GameMode = "spectator"
	GameModeSurvival  GameMode = "survival"
)

// BanListType represents a filter for the ban list.
type BanListType string

const (
	BanListTypeIPs     BanListType = "ips"
	BanListTypePlayers BanListType = "players"
)

// TimeQueryMode represents a supported /time query mode.
type TimeQueryMode string

const (
	TimeQueryModeDay      TimeQueryMode = "day"
	TimeQueryModeDaytime  TimeQueryMode = "daytime"
	TimeQueryModeTime     TimeQueryMode = "time"
	TimeQueryModeGametime TimeQueryMode = "gametime"
)

// TimePreset represents a supported /time set preset.
type TimePreset string

const (
	TimePresetDay      TimePreset = "day"
	TimePresetMidnight TimePreset = "midnight"
	TimePresetNight    TimePreset = "night"
	TimePresetNoon     TimePreset = "noon"
)

// Weather represents a supported /weather mode.
type Weather string

const (
	WeatherClear   Weather = "clear"
	WeatherRain    Weather = "rain"
	WeatherThunder Weather = "thunder"
)

// TimeValue represents a typed /time set value.
type TimeValue struct {
	text string
}

// Position represents a block position.
type Position struct {
	X int
	Y int
	Z int
}

// NewTimePresetValue returns a preset-backed time value.
func NewTimePresetValue(preset TimePreset) TimeValue {
	return TimeValue{text: string(preset)}
}

// NewTimeTickValue returns a tick-backed time value.
func NewTimeTickValue(ticks int) (TimeValue, error) {
	if ticks < 0 {
		return TimeValue{}, ValidationError{Field: "ticks", Message: nonNegativeValueMessage}
	}

	return TimeValue{text: formatInt(ticks)}, nil
}

func (v TimeValue) commandText() (string, error) {
	if v.text == "" {
		return "", ValidationError{Field: "value", Message: emptyValueMessage}
	}

	return v.text, nil
}
