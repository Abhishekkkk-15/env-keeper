package cmd

import (
	"fmt"
	"os"

	"github.com/Abhishekkkk-15/env-keeper/internal/keyring"
	"github.com/Abhishekkkk-15/env-keeper/internal/storage"
	"github.com/spf13/cobra"
)

var (
	cfgFile   string
	noKeyring bool
	store     *storage.Store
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
	rootCmd.PersistentFlags().BoolVar(&noKeyring, "no-keyring", false, "disable OS keyring integration")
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
	// 1. Try environment variable
	pass := os.Getenv("ENV_KEEPER_PASSWORD")
	if pass != "" {
		return pass, nil
	}

	// 2. Try OS Keyring
	if !noKeyring {
		keyringPass, err := keyring.GetPassword()
		if err == nil && keyringPass != "" {
			return keyringPass, nil
		}
	}

	// 3. Prompt user
	fmt.Print("Enter master password: ")
	var password string
	fmt.Scanln(&password)
	if password == "" {
		return "", fmt.Errorf("master password is required")
	}

	// 4. Offer to save to OS Keyring
	if !noKeyring {
		fmt.Print("Save master password to system keyring? [y/N]: ")
		var answer string
		fmt.Scanln(&answer)
		if answer == "y" || answer == "Y" {
			if err := keyring.SavePassword(password); err != nil {
				fmt.Printf("Warning: failed to save to keyring: %v\n", err)
			} else {
				fmt.Println("Saved master password to system keyring.")
			}
		}
	}

	return password, nil
}
