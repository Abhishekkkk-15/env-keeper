package cmd

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/Abhishekkkk-15/env-keeper/internal/crypto"
	"github.com/spf13/cobra"
)

var setPlaintext bool

var setCmd = &cobra.Command{
	Use:   "set [KEY=VALUE]",
	Short: "Set an environment variable",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		env, _, err := store.GetCurrentEnv()
		if err != nil {
			return err
		}

		var key []byte
		if !setPlaintext {
			password, err := getMasterPassword()
			if err != nil {
				return err
			}

			salt, err := base64.StdEncoding.DecodeString(store.Salt)
			if err != nil {
				return err
			}

			key = crypto.DeriveKey(password, salt)
		}

		for _, arg := range args {
			parts := strings.SplitN(arg, "=", 2)
			if len(parts) != 2 {
				return fmt.Errorf("invalid format: %s. Use KEY=VALUE", arg)
			}
			k, v := parts[0], parts[1]

			if setPlaintext {
				env.Plaintext[k] = v
				delete(env.Variables, k) // Ensure it's not in encrypted map
			} else {
				encrypted, err := crypto.Encrypt(v, key)
				if err != nil {
					return err
				}
				env.Variables[k] = encrypted
				delete(env.Plaintext, k) // Ensure it's not in plaintext map
			}
		}

		return store.Save()
	},
}

func init() {
	setCmd.Flags().BoolVarP(&setPlaintext, "plaintext", "p", false, "store the variable in plaintext (no password required)")
	rootCmd.AddCommand(setCmd)
}
