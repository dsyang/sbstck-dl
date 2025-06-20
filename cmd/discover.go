package cmd

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/alexferrari88/sbstck-dl/lib"
	"github.com/spf13/cobra"
)

// discoverCmd represents the discover command
var (
	discoverUrl    string
	discoverFormat string
	discoverOutput string
	discoverMode   string
	discoverCmd    = &cobra.Command{
		Use:   "discover",
		Short: "Discover linked Substack posts in downloaded HTML content",
		Long: `Analyze downloaded HTML files to find referenced Substack posts that haven't been downloaded yet.

This command scans HTML files in the specified directory and extracts links to other Substack posts.
It displays discovered links along with counts of how many have already been downloaded.

Execution modes:
- manual: Run discovery as a standalone command (default)
- auto: Automatically run after downloads (integration with download command)
- batch: Process entire output directories`,
		Run: func(cmd *cobra.Command, args []string) {
			startTime := time.Now()

			// Validate mode flag
			validModes := []string{"manual", "auto", "batch"}
			isValidMode := false
			for _, mode := range validModes {
				if discoverMode == mode {
					isValidMode = true
					break
				}
			}
			if !isValidMode {
				log.Fatalf("Invalid mode '%s'. Valid options are: manual, auto, batch", discoverMode)
			}

			// Validate format flag
			validFormats := []string{"html", "md", "txt"}
			isValidFormat := false
			for _, format := range validFormats {
				if discoverFormat == format {
					isValidFormat = true
					break
				}
			}
			if !isValidFormat {
				log.Fatalf("Invalid format '%s'. Valid options are: html, md, txt", discoverFormat)
			}

			if verbose {
				fmt.Printf("Starting link discovery in mode: %s\n", discoverMode)
				fmt.Printf("Scanning directory: %s\n", discoverOutput)
				fmt.Printf("Looking for format: %s\n", discoverFormat)
			}

			// Run discovery logic
			err := runDiscovery(discoverUrl, discoverOutput, discoverFormat, verbose)
			if err != nil {
				log.Fatalf("Discovery failed: %v", err)
			}

			if verbose {
				fmt.Printf("Discovery completed in %s\n", time.Since(startTime))
			}
		},
	}
)

// DiscoveryResult contains the results of link discovery
type DiscoveryResult struct {
	AllLinks      []lib.DiscoveredLink
	NewLinks      []lib.DiscoveredLink
	ExistingLinks []lib.DiscoveredLink
	Stats         DiscoveryStats
}

// DiscoveryStats contains statistics about the discovery process
type DiscoveryStats struct {
	TotalFilesScanned  int
	TotalLinksFound    int
	NewLinksFound      int
	ExistingLinksFound int
	UniqueAuthors      int
	ProcessingTimeMs   int64
	PostTrackerStats   lib.PostTrackerStats
}

// runDiscovery executes the link discovery process
func runDiscovery(targetUrl string, outputDir string, format string, verboseMode bool) error {
	ctx := context.Background()

	// Create LinkExtractor
	linkExtractor := lib.NewLinkExtractor()

	// Create PostTracker
	postTracker := lib.NewPostTracker(outputDir, format)

	if verboseMode {
		fmt.Printf("Building index of downloaded posts...\n")
	}

	// Build index of existing posts
	err := postTracker.BuildIndex(ctx)
	if err != nil {
		return fmt.Errorf("failed to build post index: %w", err)
	}

	trackerStats := postTracker.GetStats()
	if verboseMode {
		fmt.Printf("Found %d already downloaded posts\n", trackerStats.TotalDownloaded)
	}

	var discoveredLinks []lib.DiscoveredLink

	if targetUrl != "" {
		// Single file/URL discovery mode
		if verboseMode {
			fmt.Printf("Discovering links from specific URL: %s\n", targetUrl)
		}

		// For now, we'll scan all files since we need to extract from downloaded content
		// In the future, this could be enhanced to download and scan a specific URL
		discoveredLinks, err = linkExtractor.ScanDirectory(ctx, outputDir, format)
		if err != nil {
			return fmt.Errorf("failed to scan directory: %w", err)
		}
	} else {
		// Full directory discovery mode
		if verboseMode {
			fmt.Printf("Scanning directory for %s files...\n", format)
		}

		discoveredLinks, err = linkExtractor.ScanDirectory(ctx, outputDir, format)
		if err != nil {
			return fmt.Errorf("failed to scan directory: %w", err)
		}
	}

	if verboseMode {
		fmt.Printf("Found %d total links in scanned files\n", len(discoveredLinks))
	}

	// Filter links using PostTracker
	newLinks, existingLinks := postTracker.FilterDiscoveredLinks(discoveredLinks)

	// Create discovery result
	result := DiscoveryResult{
		AllLinks:      discoveredLinks,
		NewLinks:      newLinks,
		ExistingLinks: existingLinks,
		Stats: DiscoveryStats{
			TotalLinksFound:    len(discoveredLinks),
			NewLinksFound:      len(newLinks),
			ExistingLinksFound: len(existingLinks),
			UniqueAuthors:      len(lib.GetUniqueAuthors(discoveredLinks)),
			PostTrackerStats:   trackerStats,
		},
	}

	// Format and display results
	displayDiscoveryResults(result, verboseMode)

	return nil
}

// displayDiscoveryResults formats and displays the discovery results to stdout
func displayDiscoveryResults(result DiscoveryResult, verboseMode bool) {
	// Display summary header
	fmt.Printf("\n=== Link Discovery Results ===\n")

	// Display summary statistics
	fmt.Printf("Total links discovered: %d\n", result.Stats.TotalLinksFound)
	fmt.Printf("New posts to download: %d\n", result.Stats.NewLinksFound)
	fmt.Printf("Already downloaded: %d\n", result.Stats.ExistingLinksFound)
	fmt.Printf("Unique authors found: %d\n", result.Stats.UniqueAuthors)
	fmt.Printf("Posts in archive: %d\n", result.Stats.PostTrackerStats.TotalDownloaded)

	if result.Stats.NewLinksFound == 0 {
		fmt.Printf("\nNo new posts found. Your archive appears to be complete!\n")
		return
	}

	// Display new links to download
	fmt.Printf("\n=== New Posts Available for Download ===\n")

	// Group new links by author for better organization
	linksByAuthor := make(map[string][]lib.DiscoveredLink)
	for _, link := range result.NewLinks {
		linksByAuthor[link.Author] = append(linksByAuthor[link.Author], link)
	}

	for author, links := range linksByAuthor {
		fmt.Printf("\n📝 %s (%d posts):\n", author, len(links))
		for _, link := range links {
			fmt.Printf("   %s\n", link.URL)
			if verboseMode {
				fmt.Printf("      └─ Found in: %s\n", link.SourceFile)
			}
		}
	}

	// Show verbose information if requested
	if verboseMode && result.Stats.ExistingLinksFound > 0 {
		fmt.Printf("\n=== Already Downloaded Posts ===\n")

		existingByAuthor := make(map[string][]lib.DiscoveredLink)
		for _, link := range result.ExistingLinks {
			existingByAuthor[link.Author] = append(existingByAuthor[link.Author], link)
		}

		for author, links := range existingByAuthor {
			fmt.Printf("\n✅ %s (%d posts already downloaded):\n", author, len(links))
			for _, link := range links {
				fmt.Printf("   %s\n", link.URL)
				fmt.Printf("      └─ Referenced in: %s\n", link.SourceFile)
			}
		}
	}

	// Display actionable summary
	fmt.Printf("\n=== Summary ===\n")
	if result.Stats.NewLinksFound > 0 {
		fmt.Printf("🔍 Found %d new posts that could be downloaded.\n", result.Stats.NewLinksFound)
		fmt.Printf("💡 Use the download command with these URLs to expand your archive.\n")
	}
	if result.Stats.ExistingLinksFound > 0 {
		fmt.Printf("✅ %d referenced posts are already in your archive.\n", result.Stats.ExistingLinksFound)
	}
}

func init() {
	discoverCmd.Flags().StringVarP(&discoverUrl, "url", "u", "", "Discover links from a specific post URL (optional)")
	discoverCmd.Flags().StringVarP(&discoverFormat, "format", "f", "html", "File format to scan (options: \"html\", \"md\", \"txt\")")
	discoverCmd.Flags().StringVarP(&discoverOutput, "output", "o", ".", "Directory to scan for downloaded posts")
	discoverCmd.Flags().StringVarP(&discoverMode, "mode", "m", "manual", "Execution mode (options: \"manual\", \"auto\", \"batch\")")
}
