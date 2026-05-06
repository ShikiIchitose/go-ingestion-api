package config

import "testing"

func TestLoadUsesDefaultsWhenEnvironmentVariablesAreEmpty(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("RAW_EVENTS_PATH", "")
	t.Setenv("USERS_PATH", "")
	t.Setenv("TOOLS_PATH", "")

	got := Load()

	if got.Port != DefaultPort {
		t.Fatalf("Port = %q; want %q", got.Port, DefaultPort)
	}

	if got.RawEventsPath != DefaultRawEventsPath {
		t.Fatalf("RawEventsPath = %q; want %q", got.RawEventsPath, DefaultRawEventsPath)
	}

	if got.UsersPath != DefaultUsersPath {
		t.Fatalf("UsersPath = %q; want %q", got.UsersPath, DefaultUsersPath)
	}

	if got.ToolsPath != DefaultToolsPath {
		t.Fatalf("ToolsPath = %q; want %q", got.ToolsPath, DefaultToolsPath)
	}
}

func TestLoadReadsEnvironmentVariables(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("RAW_EVENTS_PATH", "/tmp/events.jsonl")
	t.Setenv("USERS_PATH", "/tmp/users.json")
	t.Setenv("TOOLS_PATH", "/tmp/tools.json")

	got := Load()

	if got.Port != "9090" {
		t.Fatalf("Port = %q; want %q", got.Port, "9090")
	}

	if got.RawEventsPath != "/tmp/events.jsonl" {
		t.Fatalf("RawEventsPath = %q; want %q", got.RawEventsPath, "/tmp/events.jsonl")
	}

	if got.UsersPath != "/tmp/users.json" {
		t.Fatalf("UsersPath = %q; want %q", got.UsersPath, "/tmp/users.json")
	}

	if got.ToolsPath != "/tmp/tools.json" {
		t.Fatalf("ToolsPath = %q; want %q", got.ToolsPath, "/tmp/tools.json")
	}
}
