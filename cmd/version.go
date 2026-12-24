package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of boltview",
	Long:  `All software has versions. This is boltview's`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("boltview v1.0 -- HEAD")
	},
}
