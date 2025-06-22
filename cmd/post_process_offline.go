package cmd

import (
	"fmt"
	"log"
	"time"

	"github.com/alexferrari88/sbstck-dl/lib"
	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

// offlineCmd represents the offline command
var (
	offlineUrl string
	offlineCmd = &cobra.Command{
		Use:   "offline",
		Short: "Process existing HTML files to download images for offline reading",
		Long: `Process existing HTML files in a folder to download all their images and create fully offline-readable versions.

This command reads HTML files from the specified folder and processes them to:
- Download all images referenced in the HTML
- Create a directory structure for each post with index.html and images/
- Modify HTML to reference local images

For each HTML file, the output will be organized as:
  <post-name>/
    ├── index.html       # Modified HTML with local image references
    └── images/         # Directory containing downloaded images
        ├── image1.jpg
        ├── image2.png
        └── ...`,
		Run: func(cmd *cobra.Command, args []string) {
			startTime := time.Now()

			if offlineUrl == "" {
				log.Fatal("url flag is required")
			}
			if processFolder == "" {
				log.Fatal("folder flag is required")
			}

			if verbose {
				fmt.Printf("Processing HTML files for offline reading from %s\n", processFolder)
				outputDir := processOutput
				if outputDir == "" {
					outputDir = processFolder
				}
				fmt.Printf("Output directory: %s\n", outputDir)
				if processFile != "" {
					fmt.Printf("Specific file: %s\n", processFile)
				}
			}

			if processDryRun {
				fmt.Println("Dry run mode - showing what would be processed...")
			}

			processor, err := lib.NewOfflineProcessor(processFolder, offlineUrl, fetcher)
			if err != nil {
				log.Fatalf("Failed to create offline processor: %v", err)
			}

			options := lib.OfflineProcessingOptions{
				SpecificFile: processFile,
				Count:        count,
				OutputDir:    processOutput,
			}

			if processDryRun {
				// For dry run, just show the configuration
				fmt.Printf("Would process HTML files in: %s\n", processFolder)
				outputDir := processOutput
				if outputDir == "" {
					outputDir = processFolder
				}
				fmt.Printf("Output directory: %s\n", outputDir)
				if processFile != "" {
					fmt.Printf("Specific file: %s\n", processFile)
				}
				if count > 0 {
					fmt.Printf("Limited to %d files\n", count)
				}
				fmt.Println("Dry run complete.")
				return
			}

			if processFile != "" && count > 0 && verbose {
				fmt.Println("Warning: --count flag is ignored when processing a specific file")
			}

			result, err := processor.ProcessFiles(ctx, options)
			if err != nil {
				log.Fatalf("Error processing files: %v", err)
			}

			if result.TotalFiles == 0 {
				if verbose {
					fmt.Println("No HTML files found to process")
				}
				return
			}

			// Show progress bar if we have files to process
			if result.TotalFiles > 0 {
				bar := progressbar.NewOptions(result.TotalFiles,
					progressbar.OptionSetWidth(25),
					progressbar.OptionSetDescription("processing files"),
					progressbar.OptionShowCount())

				// Since processing is already done, complete the bar
				for i := 0; i < result.ProcessedFiles; i++ {
					bar.Add(1)
				}
			}

			// Output results
			if !verbose {
				fmt.Printf("Processed %d files\n", result.ProcessedFiles)
			} else {
				fmt.Printf("\nProcessed %d files out of %d in %s\n", result.ProcessedFiles, result.TotalFiles, time.Since(startTime))
				fmt.Printf("Total images downloaded: %d, failed: %d\n", result.TotalImagesDownloaded, result.TotalImagesFailed)

				if len(result.ProcessedPosts) > 0 {
					fmt.Println("Created directories:")
					for _, dir := range result.ProcessedPosts {
						fmt.Printf("  - %s\n", dir)
					}
				}
			}
		},
	}
)

func init() {
	offlineCmd.Flags().StringVarP(&offlineUrl, "url", "u", "", "Specify the Substack URL to match against")
	offlineCmd.MarkFlagRequired("url")
}
