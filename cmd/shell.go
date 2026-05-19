package cmd

import (
	"encoding/base64"
	"fmt"

	"github.com/Abhishekkkk-15/env-keeper/internal/crypto"
	"github.com/spf13/cobra"
)

var shellCmd = &cobra.Command{
	Use:   "shell",
	Short: "Output shell export commands",
	RunE: func(cmd *cobra.Command, args []string) error {
		env, _, err := store.GetCurrentEnv()
		if err != nil {
			return err
		}

		// 1. Export plaintext variables immediately
		for k, val := range env.Plaintext {
			fmt.Printf("export %s='%s'\n", k, val)
		}

		// 2. Export encrypted variables if any exist
		if len(env.Variables) > 0 {
			password, err := getMasterPassword()
			if err != nil {
				return err
			}

			salt, err := base64.StdEncoding.DecodeString(store.Salt)
			if err != nil {
				return err
			}

			key := crypto.DeriveKey(password, salt)

			for k, encrypted := range env.Variables {
				decrypted, err := crypto.Decrypt(encrypted, key)
				if err != nil {
					return fmt.Errorf("failed to decrypt %s: %w", k, err)
				}
				fmt.Printf("export %s='%s'\n", k, decrypted)
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(shellCmd)
}
