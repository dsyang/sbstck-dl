package cmd

import (
	"fmt"
	"log"
	"time"

	"github.com/alexferrari88/sbstck-dl/lib"
	"github.com/spf13/cobra"
)

// findLinksCmd represents the find-links sub-command
var (
	processUrl    string
	processFolder string
	processFile   string
	processDryRun bool
	showMissing   bool
	findLinksCmd  = &cobra.Command{
		Use:   "find-links",
		Short: "Extract Substack post links from HTML files",
		Long: `Find and extract links to other Substack posts from HTML files in a folder (or a specific file)
for the specified Substack URL.`,
		Run: func(cmd *cobra.Command, args []string) {
			startTime := time.Now()

			// Validate required flags
			if processUrl == "" {
				log.Fatal("url flag is required")
			}
			if processFolder == "" {
				log.Fatal("folder flag is required")
			}

			if verbose {
				fmt.Printf("Processing files for Substack URL: %s\n", processUrl)
				fmt.Printf("Target folder: %s\n", processFolder)
				if processFile != "" {
					fmt.Printf("Specific file: %s\n", processFile)
				}
			}

			if processDryRun {
				fmt.Println("Dry run mode - showing what would be processed...")
			}

			// Create post processor
			processor, err := lib.NewPostProcessor(processUrl, processFolder)
			if err != nil {
				log.Fatalf("Failed to create post processor: %v", err)
			}

			// Set up processing options
			options := lib.ProcessingOptions{
				SpecificFile: processFile,
				Count:        count,
				ShowMissing:  showMissing,
			}

			if processDryRun {
				// For dry run, we still need to find files but not process them
				// We'll create a simple dry run that shows what would be processed
				filesToProcess, err := processor.ProcessFiles(lib.ProcessingOptions{
					SpecificFile: processFile,
					Count:        count,
					ShowMissing:  false, // Don't filter for dry run
				})
				if err != nil {
					log.Fatalf("Error during dry run: %v", err)
				}

				fmt.Printf("Would process %d files\n", filesToProcess.TotalFiles)
				fmt.Println("Dry run complete.")
				return
			}

			// Process the files
			result, err := processor.ProcessFiles(options)
			if err != nil {
				log.Fatalf("Error processing files: %v", err)
			}

			if result.TotalFiles == 0 {
				if verbose {
					fmt.Println("No HTML files found to process")
				}
				return
			}

			// Output results
			var linksToOutput []string
			if showMissing {
				linksToOutput = result.MissingLinks
			} else {
				linksToOutput = result.UniqueLinks
			}

			// Output unique links (one per line, no extra text) in non-verbose mode
			if !verbose {
				for _, link := range linksToOutput {
					fmt.Println(link)
				}
			} else {
				// Verbose output with details
				for _, link := range linksToOutput {
					fmt.Printf("  - %s\n", link)
				}

				fmt.Printf("\nProcessed %d files in %s\n", result.TotalFiles, time.Since(startTime))
				fmt.Printf("Found %d total links (%d unique) across all files\n", result.TotalLinks, len(result.UniqueLinks))
				if showMissing {
					fmt.Printf("Filtered out %d links that correspond to existing files\n", result.FilteredCount)
					fmt.Printf("Showing %d missing links\n", len(result.MissingLinks))
				}
			}
		},
	}
)

func init() {
	// Add flags to the find-links sub-command
	findLinksCmd.Flags().StringVarP(&processUrl, "url", "u", "", "Specify the Substack URL to match against")
	findLinksCmd.Flags().StringVarP(&processFolder, "folder", "f", "", "Specify the folder containing HTML files")
	findLinksCmd.Flags().StringVar(&processFile, "file", "", "Specify a specific file to process (optional)")
	findLinksCmd.Flags().BoolVarP(&processDryRun, "dry-run", "d", false, "Show what would be processed without actually processing")
	findLinksCmd.Flags().BoolVar(&showMissing, "showMissing", false, "Only show links that don't correspond to existing files in the folder")

	findLinksCmd.MarkFlagRequired("url")
	findLinksCmd.MarkFlagRequired("folder")
}
