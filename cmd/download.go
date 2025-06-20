package cmd

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/alexferrari88/sbstck-dl/lib"
	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

// downloadCmd represents the download command
var (
	downloadUrl  string
	format       string
	outputFolder string
	dryRun       bool
	autoDiscover bool
	downloadCmd  = &cobra.Command{
		Use:   "download",
		Short: "Download individual posts or the entire public archive",
		Long:  `You can provide the url of a single post or the main url of the Substack you want to download.`,
		Run: func(cmd *cobra.Command, args []string) {
			startTime := time.Now()

			// if url contains "/p/", we are downloading a single post
			if strings.Contains(downloadUrl, "/p/") {
				if verbose {
					fmt.Printf("Downloading post %s\n", downloadUrl)
				}
				if dryRun {
					fmt.Println("Dry run, exiting...")
					return
				}
				if (beforeDate != "" || afterDate != "") && verbose {
					fmt.Println("Warning: --before and --after flags are ignored when downloading a single post")
				}

				post, err := extractor.ExtractPost(ctx, downloadUrl)
				if err != nil {
					log.Fatalln(err)
				}
				downloadTime := time.Since(startTime)
				if verbose {
					fmt.Printf("Downloaded post %s in %s\n", downloadUrl, downloadTime)
				}

				path := makePath(post, outputFolder, format)
				if verbose {
					fmt.Printf("Writing post to file %s\n", path)
				}

				post.WriteToFile(path, format)

				// Run auto-discovery if requested
				if autoDiscover {
					if verbose {
						fmt.Println("\nRunning automatic link discovery...")
					}
					err := runAutoDiscovery(outputFolder, format, verbose)
					if err != nil && verbose {
						fmt.Printf("Auto-discovery failed: %v\n", err)
					}
				}

				if verbose {
					fmt.Println("Done in ", time.Since(startTime))
				}
			} else {
				// we are downloading the entire archive
				var downloadedPostsCount int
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
				urls, err = lib.FilterExistingPosts(urls, outputFolder, format)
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
				bar := progressbar.NewOptions(len(urls),
					progressbar.OptionSetWidth(25),
					progressbar.OptionSetDescription("downloading"),
					progressbar.OptionShowBytes(true))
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
						continue
					}
					bar.Add(1)
					downloadedPostsCount++
					if verbose {
						fmt.Printf("Downloading post %s\n", result.Post.CanonicalUrl)
					}
					post := result.Post

					path := makePath(post, outputFolder, format)
					if verbose {
						fmt.Printf("Writing post to file %s\n", path)
					}

					post.WriteToFile(path, format)
				}
				if verbose {
					fmt.Println("Downloaded", downloadedPostsCount, "posts, out of", len(urls))
				}

				// Run auto-discovery if requested
				if autoDiscover {
					if verbose {
						fmt.Println("\nRunning automatic link discovery...")
					}
					err := runAutoDiscovery(outputFolder, format, verbose)
					if err != nil && verbose {
						fmt.Printf("Auto-discovery failed: %v\n", err)
					}
				}

				if verbose {
					fmt.Println("Done in ", time.Since(startTime))
				}
			}
		},
	}
)

func init() {
	downloadCmd.Flags().StringVarP(&downloadUrl, "url", "u", "", "Specify the Substack url")
	downloadCmd.Flags().StringVarP(&format, "format", "f", "html", "Specify the output format (options: \"html\", \"md\", \"txt\"")
	downloadCmd.Flags().StringVarP(&outputFolder, "output", "o", ".", "Specify the download directory")
	downloadCmd.Flags().BoolVarP(&dryRun, "dry-run", "d", false, "Enable dry run")
	downloadCmd.Flags().BoolVar(&autoDiscover, "auto-discover", false, "Automatically run link discovery after downloads complete")
	downloadCmd.MarkFlagRequired("url")
}

func parseURL(toTest string) (*url.URL, error) {
	_, err := url.ParseRequestURI(toTest)
	if err != nil {
		return nil, err
	}

	u, err := url.Parse(toTest)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, err
	}

	return u, err
}

func makePath(post lib.Post, outputFolder string, format string) string {
	return fmt.Sprintf("%s/%s_%s.%s", outputFolder, lib.ConvertDateTime(post.PostDate), post.Slug, format)
}

// runAutoDiscovery runs link discovery in auto mode after downloads complete
func runAutoDiscovery(outputDir string, format string, verboseMode bool) error {
	ctx := context.Background()

	// Create LinkExtractor
	linkExtractor := lib.NewLinkExtractor()

	// Create PostTracker
	postTracker := lib.NewPostTracker(outputDir, format)

	// Build index of existing posts (quietly in auto mode)
	err := postTracker.BuildIndex(ctx)
	if err != nil {
		return fmt.Errorf("failed to build post index: %w", err)
	}

	// Scan directory for links (quietly in auto mode)
	discoveredLinks, err := linkExtractor.ScanDirectory(ctx, outputDir, format)
	if err != nil {
		return fmt.Errorf("failed to scan directory: %w", err)
	}

	// Filter links using PostTracker
	newLinks, _ := postTracker.FilterDiscoveredLinks(discoveredLinks)

	// Display results in a compact format suitable for auto mode
	if len(newLinks) > 0 {
		fmt.Printf("\n🔍 Auto-discovery found %d new posts available for download:\n", len(newLinks))

		// Group by author for compact display
		linksByAuthor := make(map[string][]lib.DiscoveredLink)
		for _, link := range newLinks {
			linksByAuthor[link.Author] = append(linksByAuthor[link.Author], link)
		}

		for author, links := range linksByAuthor {
			fmt.Printf("   📝 %s: %d new posts\n", author, len(links))
			if verboseMode {
				for _, link := range links {
					fmt.Printf("      %s\n", link.URL)
				}
			}
		}

		fmt.Printf("\n💡 Run 'sbstck-dl discover' for detailed link information.\n")
	} else {
		if verboseMode {
			fmt.Printf("✅ Auto-discovery: No new linked posts found.\n")
		}
	}

	return nil
}
