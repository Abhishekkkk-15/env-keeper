package cmd

import (
	"encoding/base64"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/env-keeper/internal/crypto"
)

var getCmd = &cobra.Command{
	Use:   "get [KEY]",
	Short: "Get an environment variable",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		k := args[0]

		password, err := getMasterPassword()
		if err != nil {
			return err
		}

		salt, err := base64.StdEncoding.DecodeString(store.Salt)
		if err != nil {
			return err
		}

		key := crypto.DeriveKey(password, salt)

		env, _, err := store.GetCurrentEnv()
		if err != nil {
			return err
		}

		encrypted, ok := env.Variables[k]
		if !ok {
			return fmt.Errorf("variable %s not found", k)
		}

		decrypted, err := crypto.Decrypt(encrypted, key)
		if err != nil {
			return fmt.Errorf("failed to decrypt (wrong password?): %w", err)
		}

		fmt.Println(decrypted)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
}
