package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List all environment variables in the current context",
	RunE: func(cmd *cobra.Command, args []string) error {
		env, _, err := store.GetCurrentEnv()
		if err != nil {
			return err
		}

		if len(env.Variables) == 0 {
			fmt.Println("No variables set.")
			return nil
		}

		for k := range env.Variables {
			fmt.Println(k)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(lsCmd)
}
