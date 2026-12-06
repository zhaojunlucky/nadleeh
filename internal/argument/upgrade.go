package argument

import (
	"github.com/spf13/cobra"
)

func addUpgradeCmd(rootCmd *cobra.Command, handlers *CommandHandlers) {
	upgradeCmd := &cobra.Command{
		Use:   "upgrade",
		Short: "Upgrade nadleeh to the latest version",
		Long:  "Download and install the latest nadleeh release via the official install script.",
		Run: func(cmd *cobra.Command, args []string) {
			if handlers != nil && handlers.UpgradeHandler != nil {
				handlers.UpgradeHandler()
			}
		},
	}

	rootCmd.AddCommand(upgradeCmd)
}
