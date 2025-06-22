package cmd

import (
	"github.com/spf13/cobra"
)

// Common flags for post-process commands
var (
	processUrl     string
	processFolder  string
	processFile    string
	processDryRun  bool
	processOutput  string
	postProcessCmd = &cobra.Command{
		Use:   "post-process",
		Short: "Post-process HTML files",
		Long:  `Post-process HTML files with various operations.`,
	}
)

func init() {
	// Add common flags to the parent post-process command
	postProcessCmd.PersistentFlags().StringVarP(&processUrl, "url", "u", "", "Specify the Substack URL to match against")
	postProcessCmd.PersistentFlags().StringVarP(&processFolder, "folder", "f", "", "Specify the folder containing HTML files")
	postProcessCmd.PersistentFlags().StringVar(&processFile, "file", "", "Specify a specific file to process (optional)")
	postProcessCmd.PersistentFlags().BoolVarP(&processDryRun, "dry-run", "d", false, "Show what would be processed without actually processing")
	postProcessCmd.PersistentFlags().StringVarP(&processOutput, "output", "o", "", "Specify the output directory (default: same as input folder)")

	postProcessCmd.MarkPersistentFlagRequired("url")
	postProcessCmd.MarkPersistentFlagRequired("folder")

	postProcessCmd.AddCommand(findLinksCmd)
	postProcessCmd.AddCommand(offlineCmd)
	postProcessCmd.AddCommand(convertCmd)
}
