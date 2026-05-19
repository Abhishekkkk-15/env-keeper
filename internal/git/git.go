package git

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Helper to run a command in a specific directory.
func runCmd(dir string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("command %s %s failed: %w (stderr: %s)", name, strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(stdout.String()), nil
}

// IsRepo checks if the directory has a git repository.
func IsRepo(dir string) bool {
	_, err := runCmd(dir, "git", "rev-parse", "--is-inside-work-tree")
	return err == nil
}

// Init initializes a new git repository in the directory.
func Init(dir string) error {
	_, err := runCmd(dir, "git", "init")
	if err != nil {
		return err
	}

	// Create a simple .gitignore to make sure we don't commit temporary files if any exist.
	// Only want to version store.json.
	gitignorePath := filepath.Join(dir, ".gitignore")
	if _, err := os.Stat(gitignorePath); os.IsNotExist(err) {
		content := "# Ignore everything except store.json\n*\n!store.json\n!.gitignore\n"
		_ = os.WriteFile(gitignorePath, []byte(content), 0600)
	}

	return nil
}

// AddRemote adds the remote URL to the repository.
func AddRemote(dir, remoteURL string) error {
	// Remove origin if it already exists, to allow changing it.
	_, _ = runCmd(dir, "git", "remote", "remove", "origin")
	_, err := runCmd(dir, "git", "remote", "add", "origin", remoteURL)
	return err
}

// GetRemote retrieves the origin remote URL.
func GetRemote(dir string) (string, error) {
	if !IsRepo(dir) {
		return "", errors.New("not a git repository")
	}
	url, err := runCmd(dir, "git", "remote", "get-url", "origin")
	if err != nil {
		return "", err
	}
	return url, nil
}

// Commit commits the store.json changes.
func Commit(dir string, message string) error {
	_, err := runCmd(dir, "git", "add", "store.json", ".gitignore")
	if err != nil {
		return err
	}

	// Check if there are any changes to commit before committing, to avoid exit code 1.
	status, err := runCmd(dir, "git", "status", "--porcelain")
	if err != nil {
		return err
	}
	if len(status) == 0 {
		return nil // Nothing to commit
	}

	_, err = runCmd(dir, "git", "commit", "-m", message)
	return err
}

// Push pushes local changes to remote.
func Push(dir string) (string, error) {
	// First, determine current branch name.
	branch, err := runCmd(dir, "git", "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || branch == "HEAD" {
		branch = "main"
		// If we're on a detached HEAD or newly initialized repo without a branch, set branch to main.
		_, _ = runCmd(dir, "git", "checkout", "-b", "main")
	}

	return runCmd(dir, "git", "push", "-u", "origin", branch)
}

// Pull pulls changes from remote.
func Pull(dir string) (string, error) {
	branch, err := runCmd(dir, "git", "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || branch == "HEAD" {
		branch = "main"
	}
	return runCmd(dir, "git", "pull", "origin", branch)
}

// CheckGitInstallation checks if the git binary is available on the system.
func CheckGitInstallation() error {
	_, err := exec.LookPath("git")
	if err != nil {
		return errors.New("git executable not found in PATH")
	}
	return nil
}
