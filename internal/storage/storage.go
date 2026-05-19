package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Env struct {
	Variables map[string]string `json:"variables"` // Encrypted
	Plaintext map[string]string `json:"plaintext"` // Non-encrypted/no-password
}

type Workspace struct {
	CurrentEnv string          `json:"current_env"`
	Envs       map[string]*Env `json:"envs"`
}

type Store struct {
	Salt             string                `json:"salt"`
	CurrentWorkspace string                `json:"current_workspace"`
	Workspaces       map[string]*Workspace `json:"workspaces"`
	filePath         string
}

func NewStore(path string) *Store {
	return &Store{
		Workspaces: make(map[string]*Workspace),
		filePath:   path,
	}
}

func Load(path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, err
		}
		return nil, err
	}

	var s Store
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	s.filePath = path
	return &s, nil
}

func (s *Store) Save() error {
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filePath, data, 0600)
}

func (s *Store) GetCurrentWorkspace() (*Workspace, string, error) {
	if s.CurrentWorkspace == "" {
		return nil, "", errors.New("no workspace selected")
	}
	ws, ok := s.Workspaces[s.CurrentWorkspace]
	if !ok {
		return nil, "", fmt.Errorf("workspace %s not found", s.CurrentWorkspace)
	}
	return ws, s.CurrentWorkspace, nil
}

func (s *Store) GetCurrentEnv() (*Env, string, error) {
	ws, wsName, err := s.GetCurrentWorkspace()
	if err != nil {
		return nil, "", err
	}
	if ws.CurrentEnv == "" {
		return nil, "", fmt.Errorf("no environment selected in workspace %s", wsName)
	}
	env, ok := ws.Envs[ws.CurrentEnv]
	if !ok {
		return nil, "", fmt.Errorf("environment %s not found in workspace %s", ws.CurrentEnv, wsName)
	}

	if env.Variables == nil {
		env.Variables = make(map[string]string)
	}
	if env.Plaintext == nil {
		env.Plaintext = make(map[string]string)
	}

	return env, ws.CurrentEnv, nil
}

func GetDefaultPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".env-keeper", "store.json")
}

func (s *Store) GetDir() string {
	return filepath.Dir(s.filePath)
}
