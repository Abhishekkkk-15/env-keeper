package cmd

import (
	"encoding/base64"
	"fmt"

	"github.com/Abhishekkkk-15/env-keeper/internal/crypto"
	"github.com/Abhishekkkk-15/env-keeper/internal/storage"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the env-keeper store",
	RunE: func(cmd *cobra.Command, args []string) error {
		salt, err := crypto.GenerateSalt()
		if err != nil {
			return err
		}

		store.Salt = base64.StdEncoding.EncodeToString(salt)

		// Create default workspace and environment
		defaultWS := "default"
		defaultEnv := "dev"

		store.CurrentWorkspace = defaultWS
		store.Workspaces = map[string]*storage.Workspace{
			defaultWS: {
				CurrentEnv: defaultEnv,
				Envs: map[string]*storage.Env{
					defaultEnv: {
						Variables: make(map[string]string),
					},
				},
			},
		}

		if err := store.Save(); err != nil {
			return err
		}

		fmt.Printf("Initialized env-keeper store at %s\n", cfgFile)
		fmt.Printf("Default workspace: %s, Environment: %s\n", defaultWS, defaultEnv)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
