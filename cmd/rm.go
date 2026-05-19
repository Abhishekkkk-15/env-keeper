package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:     "rm [KEY]",
	Aliases: []string{"remove", "delete"},
	Short:     "Remove an environment variable",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		k := args[0]

		env, _, err := store.GetCurrentEnv()
		if err != nil {
			return err
		}

		_, isPlaintext := env.Plaintext[k]
		_, isEncrypted := env.Variables[k]

		if !isPlaintext && !isEncrypted {
			return fmt.Errorf("variable %s not found", k)
		}

		delete(env.Plaintext, k)
		delete(env.Variables, k)

		if err := store.Save(); err != nil {
			return err
		}

		fmt.Printf("Variable %s successfully removed.\n", k)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(rmCmd)
}
