package cmd

import (
	"fmt"

	"github.com/Abhishekkkk-15/env-keeper/internal/keyring"
	"github.com/spf13/cobra"
)

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove the master password from the OS system keyring",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := keyring.DeletePassword(); err != nil {
			return fmt.Errorf("failed to delete master password from keyring: %w", err)
		}
		fmt.Println("Master password successfully removed from the system keyring.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}
