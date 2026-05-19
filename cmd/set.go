package cmd

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/user/env-keeper/internal/crypto"
)

var setCmd = &cobra.Command{
	Use:   "set [KEY=VALUE]",
	Short: "Set an environment variable",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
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

		for _, arg := range args {
			parts := strings.SplitN(arg, "=", 2)
			if len(parts) != 2 {
				return fmt.Errorf("invalid format: %s. Use KEY=VALUE", arg)
			}
			k, v := parts[0], parts[1]

			encrypted, err := crypto.Encrypt(v, key)
			if err != nil {
				return err
			}

			env.Variables[k] = encrypted
		}

		return store.Save()
	},
}

func init() {
	rootCmd.AddCommand(setCmd)
}
