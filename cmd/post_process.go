package cmd

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/spf13/cobra"
)

// postProcessCmd represents the post-process command
var (
	processUrl     string
	processFolder  string
	processFile    string
	processDryRun  bool
	postProcessCmd = &cobra.Command{
		Use:   "post-process",
		Short: "Post-process HTML files to extract Substack post links",
		Long: `Post-process HTML files in a folder (or a specific file) to find and extract
links to other Substack posts for the specified Substack URL.`,
		Run: func(cmd *cobra.Command, args []string) {
			startTime := time.Now()

			// Validate required flags
			if processUrl == "" {
				log.Fatal("url flag is required")
			}
			if processFolder == "" {
				log.Fatal("folder flag is required")
			}

			// Validate and parse the Substack URL
			substackURL, err := parseAndValidateSubstackURL(processUrl)
			if err != nil {
				log.Fatalf("Invalid Substack URL: %v", err)
			}

			// Check if folder exists
			if _, err := os.Stat(processFolder); os.IsNotExist(err) {
				log.Fatalf("Folder does not exist: %s", processFolder)
			}

			if verbose {
				fmt.Printf("Processing files for Substack: %s\n", substackURL.Host)
				fmt.Printf("Target folder: %s\n", processFolder)
				if processFile != "" {
					fmt.Printf("Specific file: %s\n", processFile)
				}
			}

			if processDryRun {
				fmt.Println("Dry run mode - showing what would be processed...")
			}

			var filesToProcess []string
			var err2 error

			// Determine which files to process
			if processFile != "" {
				// Process specific file
				filePath := filepath.Join(processFolder, processFile)
				if _, err := os.Stat(filePath); os.IsNotExist(err) {
					log.Fatalf("File does not exist: %s", filePath)
				}
				filesToProcess = []string{filePath}
			} else {
				// Process all HTML files in folder
				filesToProcess, err2 = findHTMLFiles(processFolder)
				if err2 != nil {
					log.Fatalf("Error finding HTML files: %v", err2)
				}
			}

			if len(filesToProcess) == 0 {
				if verbose {
					fmt.Println("No HTML files found to process")
				}
				return
			}

			// Apply count limit if specified
			if count > 0 && len(filesToProcess) > count {
				filesToProcess = filesToProcess[:count]
				if verbose {
					fmt.Printf("Limiting to %d files due to --count flag\n", count)
				}
			}

			if verbose {
				fmt.Printf("Found %d HTML files to process\n", len(filesToProcess))
			}

			if processDryRun {
				fmt.Printf("Would process %d files:\n", len(filesToProcess))
				for _, file := range filesToProcess {
					fmt.Printf("  - %s\n", file)
				}
				fmt.Println("Dry run complete.")
				return
			}

			// Process the files and collect all unique links
			allLinks := make(map[string][]string) // map of URL to list of files containing it
			uniqueLinks := make(map[string]bool)  // set of unique URLs
			totalLinks := 0

			for _, filePath := range filesToProcess {
				links, err := extractSubstackLinks(filePath, substackURL)
				if err != nil {
					if verbose {
						fmt.Printf("Error processing %s: %v\n", filePath, err)
					}
					continue
				}

				if verbose && len(links) > 0 {
					fmt.Printf("\nFile: %s\n", filePath)
				}

				for _, link := range links {
					if verbose {
						fmt.Printf("  - %s\n", link)
					}

					// Track unique links and which files they came from
					if !uniqueLinks[link] {
						uniqueLinks[link] = true
						allLinks[link] = []string{filePath}
					} else {
						allLinks[link] = append(allLinks[link], filePath)
					}
					totalLinks++
				}
			}

			// Output unique links (one per line, no extra text) in non-verbose mode
			if !verbose {
				for link := range uniqueLinks {
					fmt.Println(link)
				}
			}

			if verbose {
				fmt.Printf("\nProcessed %d files in %s\n", len(filesToProcess), time.Since(startTime))
				fmt.Printf("Found %d total links (%d unique) across all files\n", totalLinks, len(uniqueLinks))
			}
		},
	}
)

func init() {
	postProcessCmd.Flags().StringVarP(&processUrl, "url", "u", "", "Specify the Substack URL to match against")
	postProcessCmd.Flags().StringVarP(&processFolder, "folder", "f", "", "Specify the folder containing HTML files")
	postProcessCmd.Flags().StringVar(&processFile, "file", "", "Specify a specific file to process (optional)")
	postProcessCmd.Flags().BoolVarP(&processDryRun, "dry-run", "d", false, "Show what would be processed without actually processing")

	postProcessCmd.MarkFlagRequired("url")
	postProcessCmd.MarkFlagRequired("folder")
}

// parseAndValidateSubstackURL parses and validates that the URL is a valid Substack URL
func parseAndValidateSubstackURL(urlStr string) (*url.URL, error) {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL: %w", err)
	}

	if parsedURL.Scheme == "" {
		parsedURL.Scheme = "https"
	}

	if parsedURL.Host == "" {
		return nil, fmt.Errorf("URL must have a host")
	}

	return parsedURL, nil
}

// findHTMLFiles finds all HTML files in the given directory (non-recursive)
func findHTMLFiles(dir string) ([]string, error) {
	pattern := filepath.Join(dir, "*.html")
	htmlFiles, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}

	// Also check for .HTML extension (case insensitive)
	patternUpper := filepath.Join(dir, "*.HTML")
	htmlFilesUpper, err := filepath.Glob(patternUpper)
	if err != nil {
		return htmlFiles, nil // Return what we have so far
	}

	// Combine both results
	htmlFiles = append(htmlFiles, htmlFilesUpper...)

	return htmlFiles, nil
}

// extractSubstackLinks extracts all Substack post links from an HTML file that match the given Substack URL
func extractSubstackLinks(filePath string, substackURL *url.URL) ([]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	doc, err := goquery.NewDocumentFromReader(file)
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var links []string
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}

		// Parse the link URL
		linkURL, err := url.Parse(href)
		if err != nil {
			return
		}

		// Handle relative URLs by making them absolute
		if linkURL.Host == "" && linkURL.Path != "" {
			linkURL.Host = substackURL.Host
			linkURL.Scheme = substackURL.Scheme
		}

		// Check if this is a Substack post link for our target domain
		if linkURL.Host == substackURL.Host && strings.Contains(linkURL.Path, "/p/") {
			sanitizedURL := sanitizeSubstackPostURL(linkURL)
			if sanitizedURL != "" {
				links = append(links, sanitizedURL)
			}
		}
	})

	return links, nil
}

// sanitizeSubstackPostURL cleans a Substack post URL to the format {baseURL}/p/{slug}
func sanitizeSubstackPostURL(linkURL *url.URL) string {
	// Find the "/p/" in the path
	pIndex := strings.Index(linkURL.Path, "/p/")
	if pIndex == -1 {
		return ""
	}

	// Extract everything after "/p/"
	pathAfterP := linkURL.Path[pIndex+3:]

	// Split by "/" to get the slug (first segment after /p/)
	segments := strings.Split(pathAfterP, "/")
	if len(segments) == 0 || segments[0] == "" {
		return ""
	}

	slug := segments[0]

	// Construct the clean URL: {scheme}://{host}/p/{slug}
	cleanURL := fmt.Sprintf("%s://%s/p/%s", linkURL.Scheme, linkURL.Host, slug)

	return cleanURL
}
