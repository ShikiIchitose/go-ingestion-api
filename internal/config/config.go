package config

import "os"

const (
	DefaultPort          = "8080"
	DefaultRawEventsPath = "data/raw/events.jsonl"
	DefaultUsersPath     = "testdata/reference/users.json"
	DefaultToolsPath     = "testdata/reference/tools.json"
)

type Config struct {
	Port          string
	RawEventsPath string
	UsersPath     string
	ToolsPath     string
}

func Load() Config {
	return Config{
		Port:          envOrDefault("PORT", DefaultPort),
		RawEventsPath: envOrDefault("RAW_EVENTS_PATH", DefaultRawEventsPath),
		UsersPath:     envOrDefault("USERS_PATH", DefaultUsersPath),
		ToolsPath:     envOrDefault("TOOLS_PATH", DefaultToolsPath),
	}
}

func envOrDefault(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	return value
}
