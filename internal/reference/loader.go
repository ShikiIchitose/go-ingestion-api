package reference

import (
	"encoding/json"
	"fmt"
	"os"
)

type User struct {
	UserID   string `json:"user_id"`
	TeamName string `json:"team_name"`
}

type Tool struct {
	ToolCode string `json:"tool_code"`
	ToolName string `json:"tool_name"`
}

type Store struct {
	userIDs   map[string]struct{}
	toolCodes map[string]struct{}
}

func Load(usersPath string, toolsPath string) (*Store, error) {
	users, err := loadUsers(usersPath)
	if err != nil {
		return nil, fmt.Errorf("load users: %w", err)
	}

	tools, err := loadTools(toolsPath)
	if err != nil {
		return nil, fmt.Errorf("load tools: %w", err)
	}

	return NewStore(users, tools), nil
}

func NewStore(users []User, tools []Tool) *Store {
	store := &Store{
		userIDs:   make(map[string]struct{}, len(users)),
		toolCodes: make(map[string]struct{}, len(tools)),
	}

	for _, user := range users {
		if user.UserID == "" {
			continue
		}

		store.userIDs[user.UserID] = struct{}{}
	}

	for _, tool := range tools {
		if tool.ToolCode == "" {
			continue
		}

		store.toolCodes[tool.ToolCode] = struct{}{}
	}

	return store
}

func (s *Store) HasUserID(userID string) bool {
	if s == nil {
		return false
	}

	_, ok := s.userIDs[userID]
	return ok
}

func (s *Store) HasToolCode(toolCode string) bool {
	if s == nil {
		return false
	}

	_, ok := s.toolCodes[toolCode]
	return ok
}

func loadUsers(path string) ([]User, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var users []User
	if err := json.Unmarshal(data, &users); err != nil {
		return nil, err
	}

	return users, nil
}

func loadTools(path string) ([]Tool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var tools []Tool
	if err := json.Unmarshal(data, &tools); err != nil {
		return nil, err
	}

	return tools, nil
}
