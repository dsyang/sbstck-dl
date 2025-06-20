package cmd

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/alexferrari88/sbstck-dl/lib"
	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

var (
	downloadWithImagesCmd = &cobra.Command{
		Use:   "download-with-images",
		Short: "Download posts with all images for offline reading",
		Long: `Download Substack posts along with all their images and create fully offline-readable versions.

You can provide the URL of a single post or the main URL of the Substack newsletter.

For single posts, the output will be organized as:
  <post-name>/
    ├── original.html    # Original downloaded HTML
    ├── index.html       # Modified HTML with local image references
    └── images/         # Directory containing downloaded images
        ├── image1.jpg
        ├── image2.png
        └── ...

For multiple posts, each post will have its own directory with the same structure.`,
		Run: func(cmd *cobra.Command, args []string) {
			startTime := time.Now()

			// Check if we're downloading a single post or multiple posts
			if strings.Contains(downloadUrl, "/p/") {
				// Single post download
				if verbose {
					fmt.Printf("Downloading post with images from %s\n", downloadUrl)
				}
				if dryRun {
					fmt.Println("Dry run, exiting...")
					return
				}
				if (beforeDate != "" || afterDate != "") && verbose {
					fmt.Println("Warning: --before and --after flags are ignored when downloading a single post")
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
			} else {
				// Multiple posts download from newsletter URL
				var processedPostsCount int
				dateFilterfunc := makeDateFilterFunc(beforeDate, afterDate)
				urls, err := extractor.GetAllPostsURLs(ctx, downloadUrl, dateFilterfunc, count)
				urlsCount := len(urls)
				if err != nil {
					log.Fatalln(err)
				}
				if urlsCount == 0 {
					if verbose {
						fmt.Println("No posts found, exiting...")
					}
					return
				}
				if verbose {
					fmt.Printf("Found %d posts\n", urlsCount)
				}
				if dryRun {
					fmt.Printf("Found %d posts\n", urlsCount)
					fmt.Println("Dry run, exiting...")
					return
				}

				// Filter out existing posts with images
				urls, err = lib.FilterExistingPostsWithImages(urls, outputFolder)
				if err != nil {
					if verbose {
						fmt.Println("Error filtering existing posts:", err)
					}
				}
				if len(urls) == 0 {
					if verbose {
						fmt.Println("No new posts found, exiting...")
					}
					return
				}

				// Create the image localizer
				localizer := lib.NewImageLocalizer(fetcher)

				// Process multiple posts
				bar := progressbar.NewOptions(len(urls),
					progressbar.OptionSetWidth(25),
					progressbar.OptionSetDescription("processing posts"),
					progressbar.OptionShowCount())

				for result := range extractor.ExtractAllPosts(ctx, urls) {
					select {
					case <-ctx.Done():
						log.Fatalln("context cancelled")
					default:
					}
					if result.Err != nil {
						if verbose {
							fmt.Printf("Error downloading post %s: %s\n", result.Post.CanonicalUrl, result.Err)
							fmt.Println("Skipping...")
						}
						bar.Add(1)
						continue
					}

					if verbose {
						fmt.Printf("Processing post with images: %s\n", result.Post.Title)
					}

					// Process the post with image localization
					locResult, err := localizer.LocalizeImages(ctx, result.Post, outputFolder)
					if err != nil {
						if verbose {
							fmt.Printf("Error localizing images for post %s: %s\n", result.Post.CanonicalUrl, err)
							fmt.Println("Skipping...")
						}
						bar.Add(1)
						continue
					}

					processedPostsCount++
					bar.Add(1)

					if verbose {
						fmt.Printf("Successfully processed: %s\n", locResult.PostDirectory)
						fmt.Printf("Images downloaded: %d, failed: %d\n", locResult.ImagesDownloaded, locResult.ImagesFailed)
					}
				}

				if verbose {
					fmt.Printf("Processed %d posts out of %d, in %s\n", processedPostsCount, len(urls), time.Since(startTime))
				}
			}
		},
	}
)

func init() {
	downloadWithImagesCmd.Flags().StringVarP(&downloadUrl, "url", "u", "", "Specify the Substack URL (single post or newsletter)")
	downloadWithImagesCmd.Flags().StringVarP(&outputFolder, "output", "o", ".", "Specify the download directory")
	downloadWithImagesCmd.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "Enable dry run")
	downloadWithImagesCmd.MarkFlagRequired("url")
}
