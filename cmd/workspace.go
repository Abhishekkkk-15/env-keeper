package cmd

import (
	"fmt"

	"github.com/Abhishekkkk-15/env-keeper/internal/storage"
	"github.com/spf13/cobra"
)

var workspaceCmd = &cobra.Command{
	Use:   "workspace",
	Short: "Manage workspaces",
}

var wsListCmd = &cobra.Command{
	Use:   "ls",
	Short: "List workspaces",
	Run: func(cmd *cobra.Command, args []string) {
		for name := range store.Workspaces {
			prefix := "  "
			if name == store.CurrentWorkspace {
				prefix = "* "
			}
			fmt.Printf("%s%s\n", prefix, name)
		}
	},
}

var wsCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new workspace",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		if _, ok := store.Workspaces[name]; ok {
			return fmt.Errorf("workspace %s already exists", name)
		}
		store.Workspaces[name] = &storage.Workspace{
			CurrentEnv: "dev",
			Envs: map[string]*storage.Env{
				"dev": {Variables: make(map[string]string)},
			},
		}
		return store.Save()
	},
}

var wsUseCmd = &cobra.Command{
	Use:   "use [name]",
	Short: "Switch to a workspace",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		if _, ok := store.Workspaces[name]; !ok {
			return fmt.Errorf("workspace %s not found", name)
		}
		store.CurrentWorkspace = name
		return store.Save()
	},
}

func init() {
	rootCmd.AddCommand(workspaceCmd)
	workspaceCmd.AddCommand(wsListCmd)
	workspaceCmd.AddCommand(wsCreateCmd)
	workspaceCmd.AddCommand(wsUseCmd)
}
