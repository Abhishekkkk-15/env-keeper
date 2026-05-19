package cmd

import (
	"fmt"

	"github.com/Abhishekkkk-15/env-keeper/internal/git"
	"github.com/Abhishekkkk-15/env-keeper/internal/storage"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Synchronize the encrypted store using Git",
}

var syncSetupCmd = &cobra.Command{
	Use:   "setup [remote-git-url]",
	Short: "Setup Git remote repository for synchronization",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := git.CheckGitInstallation(); err != nil {
			return err
		}

		dir := store.GetDir()
		remoteURL := args[0]

		fmt.Printf("Initializing Git repository at %s...\n", dir)
		if err := git.Init(dir); err != nil {
			return fmt.Errorf("failed to initialize git repository: %w", err)
		}

		fmt.Printf("Setting remote origin to %s...\n", remoteURL)
		if err := git.AddRemote(dir, remoteURL); err != nil {
			return fmt.Errorf("failed to add remote: %w", err)
		}

		fmt.Println("Git synchronization setup completed successfully.")
		fmt.Println("Run 'env-keeper sync push' to upload your local store.")
		return nil
	},
}

var syncPushCmd = &cobra.Command{
	Use:   "push",
	Short: "Commit and push local store changes to the Git remote repository",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := git.CheckGitInstallation(); err != nil {
			return err
		}

		dir := store.GetDir()
		if !git.IsRepo(dir) {
			return fmt.Errorf("git is not set up. Run 'env-keeper sync setup <remote-url>' first")
		}

		fmt.Println("Saving current store...")
		if err := store.Save(); err != nil {
			return fmt.Errorf("failed to save local store: %w", err)
		}

		fmt.Println("Committing changes...")
		if err := git.Commit(dir, "chore: update env-keeper encrypted store"); err != nil {
			return fmt.Errorf("failed to commit: %w", err)
		}

		fmt.Println("Pushing to remote repository...")
		output, err := git.Push(dir)
		if err != nil {
			return fmt.Errorf("failed to push: %w\nOutput: %s", err, output)
		}

		fmt.Println("Store pushed successfully.")
		return nil
	},
}

var syncPullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Pull remote store changes from the Git remote repository",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := git.CheckGitInstallation(); err != nil {
			return err
		}

		dir := store.GetDir()
		if !git.IsRepo(dir) {
			return fmt.Errorf("git is not set up. Run 'env-keeper sync setup <remote-url>' first")
		}

		fmt.Println("Pulling from remote repository...")
		output, err := git.Pull(dir)
		if err != nil {
			return fmt.Errorf("failed to pull: %w\nOutput: %s", err, output)
		}

		fmt.Println("Reloading store...")
		s, err := LoadStoreFromFile()
		if err != nil {
			return fmt.Errorf("failed to reload store after pull: %w", err)
		}
		store = s

		fmt.Println("Store pulled and reloaded successfully.")
		return nil
	},
}

var syncStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show remote Git sync configuration status",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := git.CheckGitInstallation(); err != nil {
			return err
		}

		dir := store.GetDir()
		if !git.IsRepo(dir) {
			fmt.Println("Git synchronization is not set up.")
			fmt.Println("Run 'env-keeper sync setup <remote-url>' to configure it.")
			return nil
		}

		url, err := git.GetRemote(dir)
		if err != nil {
			return fmt.Errorf("failed to get remote info: %w", err)
		}

		fmt.Printf("Git synchronization is configured.\n")
		fmt.Printf("Storage path: %s\n", dir)
		fmt.Printf("Remote URL:   %s\n", url)
		return nil
	},
}

// Helper to reload store from file config
func LoadStoreFromFile() (*storage.Store, error) {
	if cfgFile == "" {
		cfgFile = store.GetDir() + "/store.json"
	}
	s, err := storage.Load(cfgFile)
	return s, err
}

func init() {
	rootCmd.AddCommand(syncCmd)
	syncCmd.AddCommand(syncSetupCmd)
	syncCmd.AddCommand(syncPushCmd)
	syncCmd.AddCommand(syncPullCmd)
	syncCmd.AddCommand(syncStatusCmd)
}
