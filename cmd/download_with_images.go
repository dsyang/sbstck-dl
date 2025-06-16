package cmd

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/alexferrari88/sbstck-dl/lib"
	"github.com/spf13/cobra"
)

var (
	downloadWithImagesCmd = &cobra.Command{
		Use:   "download-with-images",
		Short: "Download posts with all images localized for offline reading",
		Long: `Download a Substack post along with all its images and create a fully offline-readable version.

The output will be organized as:
  <post-name>/
    ├── original.html    # Original downloaded HTML
    ├── index.html       # Modified HTML with local image references
    └── images/         # Directory containing downloaded images
        ├── image1.jpg
        ├── image2.png
        └── ...`,
		Run: func(cmd *cobra.Command, args []string) {
			startTime := time.Now()

			// Only support single post downloads for now
			if !strings.Contains(downloadUrl, "/p/") {
				log.Fatal("Error: This command currently only supports downloading individual posts (URLs containing '/p/')")
			}

			if verbose {
				fmt.Printf("Downloading post with images from %s\n", downloadUrl)
			}

			if dryRun {
				fmt.Println("Dry run - would download post and localize images")
				return
			}

			// Extract the post
			post, err := extractor.ExtractPost(ctx, downloadUrl)
			if err != nil {
				log.Fatalf("Failed to extract post: %v", err)
			}

			if verbose {
				fmt.Printf("Extracted post: %s\n", post.Title)
			}

			// Create the image localizer
			localizer := lib.NewImageLocalizer(fetcher)

			// Process the post with image localization
			result, err := localizer.LocalizeImages(ctx, post, outputFolder)
			if err != nil {
				log.Fatalf("Failed to localize images: %v", err)
			}

			if verbose {
				fmt.Printf("Successfully processed post in %s\n", time.Since(startTime))
				fmt.Printf("Post directory: %s\n", result.PostDirectory)
				fmt.Printf("Images downloaded: %d\n", result.ImagesDownloaded)
				fmt.Printf("Images failed: %d\n", result.ImagesFailed)
			}
		},
	}
)

func init() {
	downloadWithImagesCmd.Flags().StringVarP(&downloadUrl, "url", "u", "", "Specify the Substack post URL")
	downloadWithImagesCmd.Flags().StringVarP(&outputFolder, "output", "o", ".", "Specify the download directory")
	downloadWithImagesCmd.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "Enable dry run")
	downloadWithImagesCmd.MarkFlagRequired("url")
}