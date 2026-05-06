package reference

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewStoreBuildsLookupSets(t *testing.T) {
	store := NewStore(
		[]User{
			{UserID: "usr_0001", TeamName: "Engineering"},
			{UserID: "usr_0002", TeamName: "Security"},
		},
		[]Tool{
			{ToolCode: "chatgpt_enterprise", ToolName: "ChatGPT Enterprise"},
			{ToolCode: "github_copilot_enterprise", ToolName: "GitHub Copilot Enterprise"},
		},
	)

	if !store.HasUserID("usr_0001") {
		t.Fatal("expected usr_0001 to exist")
	}

	if store.HasUserID("usr_unknown") {
		t.Fatal("expected usr_unknown not to exist")
	}

	if !store.HasToolCode("chatgpt_enterprise") {
		t.Fatal("expected chatgpt_enterprise to exist")
	}

	if store.HasToolCode("unknown_tool") {
		t.Fatal("expected unknown_tool not to exist")
	}
}

func TestLoadReadsReferenceFiles(t *testing.T) {
	tempDir := t.TempDir()

	usersPath := filepath.Join(tempDir, "users.json")
	toolsPath := filepath.Join(tempDir, "tools.json")

	writeFile(t, usersPath, `[
  {
    "user_id": "usr_0001",
    "team_name": "Engineering"
  },
  {
    "user_id": "usr_0002",
    "team_name": "Security"
  }
]`)

	writeFile(t, toolsPath, `[
  {
    "tool_code": "chatgpt_enterprise",
    "tool_name": "ChatGPT Enterprise"
  },
  {
    "tool_code": "github_copilot_enterprise",
    "tool_name": "GitHub Copilot Enterprise"
  }
]`)

	store, err := Load(usersPath, toolsPath)
	if err != nil {
		t.Fatalf("expected reference files to load, got error: %v", err)
	}

	if !store.HasUserID("usr_0001") {
		t.Fatal("expected usr_0001 to exist")
	}

	if !store.HasToolCode("github_copilot_enterprise") {
		t.Fatal("expected github_copilot_enterprise to exist")
	}
}

func TestLoadReturnsErrorWhenUsersFileIsMissing(t *testing.T) {
	tempDir := t.TempDir()

	usersPath := filepath.Join(tempDir, "missing_users.json")
	toolsPath := filepath.Join(tempDir, "tools.json")

	writeFile(t, toolsPath, `[
  {
    "tool_code": "chatgpt_enterprise",
    "tool_name": "ChatGPT Enterprise"
  }
]`)

	if _, err := Load(usersPath, toolsPath); err == nil {
		t.Fatal("expected missing users file to return error")
	}
}

func TestLoadReturnsErrorWhenToolsFileIsMissing(t *testing.T) {
	tempDir := t.TempDir()

	usersPath := filepath.Join(tempDir, "users.json")
	toolsPath := filepath.Join(tempDir, "missing_tools.json")

	writeFile(t, usersPath, `[
  {
    "user_id": "usr_0001",
    "team_name": "Engineering"
  }
]`)

	if _, err := Load(usersPath, toolsPath); err == nil {
		t.Fatal("expected missing tools file to return error")
	}
}

func TestLoadReturnsErrorWhenUsersFileIsInvalidJSON(t *testing.T) {
	tempDir := t.TempDir()

	usersPath := filepath.Join(tempDir, "users.json")
	toolsPath := filepath.Join(tempDir, "tools.json")

	writeFile(t, usersPath, `[
  {
    "user_id": "usr_0001",
    "team_name": "Engineering"
  }
`)

	writeFile(t, toolsPath, `[
  {
    "tool_code": "chatgpt_enterprise",
    "tool_name": "ChatGPT Enterprise"
  }
]`)

	if _, err := Load(usersPath, toolsPath); err == nil {
		t.Fatal("expected invalid users JSON to return error")
	}
}

func TestLoadReturnsErrorWhenToolsFileIsInvalidJSON(t *testing.T) {
	tempDir := t.TempDir()

	usersPath := filepath.Join(tempDir, "users.json")
	toolsPath := filepath.Join(tempDir, "tools.json")

	writeFile(t, usersPath, `[
  {
    "user_id": "usr_0001",
    "team_name": "Engineering"
  }
]`)

	writeFile(t, toolsPath, `[
  {
    "tool_code": "chatgpt_enterprise",
    "tool_name": "ChatGPT Enterprise"
  }
`)

	if _, err := Load(usersPath, toolsPath); err == nil {
		t.Fatal("expected invalid tools JSON to return error")
	}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write test file %s: %v", path, err)
	}
}
