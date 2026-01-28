package cmd

import (
	"fmt"
	"log"
	"time"

	"github.com/alexferrari88/sbstck-dl/lib"
	"github.com/spf13/cobra"
)

// localizeImagesCmd represents the localize-images sub-command
var localizeImagesCmd = &cobra.Command{
	Use:   "localize-images",
	Short: "Rewrite HTML to reference local images",
	Long: `Rewrite HTML files to reference local images instead of remote URLs.

This command processes HTML files in post directories (containing index.html and images/)
and updates image references (src, srcset attributes) to point to local images.

This is useful when you have already downloaded images but the HTML still references
remote URLs (e.g., in srcset attributes for responsive images).

Example directory structure expected:
  <folder>/
    ├── post-name-1/
    │   ├── index.html      # HTML file to process
    │   └── images/         # Directory containing downloaded images
    │       ├── abc123_image1.png
    │       └── def456_image2.jpg
    └── post-name-2/
        ├── index.html
        └── images/
            └── ...

The command will:
- Find all post directories containing index.html and images/
- Match remote URLs to local images by filename
- Rewrite the HTML to use local image paths`,
	Run: func(cmd *cobra.Command, args []string) {
		startTime := time.Now()

		if processFolder == "" {
			log.Fatal("folder flag is required")
		}

		if verbose {
			fmt.Printf("Localizing image references in HTML files from %s\n", processFolder)
			if processFile != "" {
				fmt.Printf("Specific path: %s\n", processFile)
			}
		}

		if processDryRun {
			fmt.Println("Dry run mode - showing what would be processed...")
		}

		processor, err := lib.NewLocalizeImagesProcessor(processFolder)
		if err != nil {
			log.Fatalf("Failed to create localize images processor: %v", err)
		}

		options := lib.LocalizeImagesOptions{
			SpecificFile: processFile,
			Count:        count,
			OutputDir:    processOutput,
		}

		if processDryRun {
			// For dry run, show what would be processed
			result, err := processor.ProcessFiles(lib.LocalizeImagesOptions{
				SpecificFile: processFile,
				Count:        count,
			})
			if err != nil {
				log.Fatalf("Error during dry run: %v", err)
			}

			fmt.Printf("Would process %d post directories\n", result.TotalFiles)
			if len(result.ProcessedPosts) > 0 {
				fmt.Println("Directories to process:")
				for _, dir := range result.ProcessedPosts {
					fmt.Printf("  - %s\n", dir)
				}
			}
			fmt.Println("Dry run complete.")
			return
		}

		result, err := processor.ProcessFiles(options)
		if err != nil {
			log.Fatalf("Error processing files: %v", err)
		}

		if result.TotalFiles == 0 {
			if verbose {
				fmt.Println("No post directories found to process")
			}
			return
		}

		// Output results
		if !verbose {
			fmt.Printf("Processed %d directories, localized %d URLs\n", result.ProcessedFiles, result.URLsLocalized)
		} else {
			fmt.Printf("\nProcessed %d directories out of %d in %s\n", result.ProcessedFiles, result.TotalFiles, time.Since(startTime))
			fmt.Printf("Found %d remote URLs, localized %d\n", result.TotalURLsFound, result.URLsLocalized)

			if len(result.ProcessedPosts) > 0 {
				fmt.Println("Processed directories:")
				for _, dir := range result.ProcessedPosts {
					fmt.Printf("  - %s\n", dir)
				}
			}
		}
	},
}

func init() {
	// No additional flags needed - uses common post-process flags
}
