package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/user/env-keeper/internal/storage"
)

var (
	cfgFile string
	store   *storage.Store
)

var rootCmd = &cobra.Command{
	Use:   "env-keeper",
	Short: "Advanced environment variable manager",
	Long:  `A secure tool to manage environment variables across workspaces and environments.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initStore)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.env-keeper/store.json)")
}

func initStore() {
	if cfgFile == "" {
		cfgFile = storage.GetDefaultPath()
	}

	s, err := storage.Load(cfgFile)
	if err != nil {
		// If it doesn't exist, we'll handle it in the 'init' command or other commands
		store = storage.NewStore(cfgFile)
	} else {
		store = s
	}
}

func getMasterPassword() (string, error) {
	pass := os.Getenv("ENV_KEEPER_PASSWORD")
	if pass != "" {
		return pass, nil
	}

	fmt.Print("Enter master password: ")
	var password string
	fmt.Scanln(&password)
	if password == "" {
		return "", fmt.Errorf("master password is required")
	}
	return password, nil
}
