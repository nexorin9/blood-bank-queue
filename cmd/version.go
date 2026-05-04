package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var version string = "0.1.0"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示版本信息",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("blood-bank-queue version %s\n", version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
