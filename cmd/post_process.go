package cmd

import (
	"github.com/spf13/cobra"
)

// postProcessCmd represents the parent post-process command
var postProcessCmd = &cobra.Command{
	Use:   "post-process",
	Short: "Post-process HTML files",
	Long:  `Post-process HTML files with various operations.`,
}

func init() {
	postProcessCmd.AddCommand(findLinksCmd)
}
