package cmd

import (
	"fmt"

	"github.com/Abhishekkkk-15/env-keeper/internal/storage"
	"github.com/spf13/cobra"
)

var envCmd = &cobra.Command{
	Use:   "env",
	Short: "Manage environments within the current workspace",
}

var envListCmd = &cobra.Command{
	Use:   "ls",
	Short: "List environments",
	RunE: func(cmd *cobra.Command, args []string) error {
		ws, _, err := store.GetCurrentWorkspace()
		if err != nil {
			return err
		}
		for name := range ws.Envs {
			prefix := "  "
			if name == ws.CurrentEnv {
				prefix = "* "
			}
			fmt.Printf("%s%s\n", prefix, name)
		}
		return nil
	},
}

var envCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new environment",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ws, _, err := store.GetCurrentWorkspace()
		if err != nil {
			return err
		}
		name := args[0]
		if _, ok := ws.Envs[name]; ok {
			return fmt.Errorf("environment %s already exists", name)
		}
		ws.Envs[name] = &storage.Env{Variables: make(map[string]string)}
		return store.Save()
	},
}

var envUseCmd = &cobra.Command{
	Use:   "use [name]",
	Short: "Switch to an environment",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ws, _, err := store.GetCurrentWorkspace()
		if err != nil {
			return err
		}
		name := args[0]
		if _, ok := ws.Envs[name]; !ok {
			return fmt.Errorf("environment %s not found", name)
		}
		ws.CurrentEnv = name
		return store.Save()
	},
}

func init() {
	rootCmd.AddCommand(envCmd)
	envCmd.AddCommand(envListCmd)
	envCmd.AddCommand(envCreateCmd)
	envCmd.AddCommand(envUseCmd)
}
