package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/alexferrari88/sbstck-dl/lib"
	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

var offlineCmd = &cobra.Command{
	Use:   "offline",
	Short: "Process existing HTML files to download images for offline reading",
	Long: `Process existing HTML files in a folder to download all their images and create fully offline-readable versions.

This command reads HTML files from the specified folder and processes them to:
- Download all images referenced in the HTML
- Create a directory structure for each post with original.html, index.html, and images/
- Modify HTML to reference local images

For each HTML file, the output will be organized as:
  <post-name>/
    ├── original.html    # Copy of the original HTML file
    ├── index.html       # Modified HTML with local image references
    └── images/         # Directory containing downloaded images
        ├── image1.jpg
        ├── image2.png
        └── ...`,
	Run: func(cmd *cobra.Command, args []string) {
		startTime := time.Now()

		if processDryRun {
			// Find HTML files to process for dry run
			htmlFiles, err := findHTMLFilesToProcess(processFolder, processFile)
			if err != nil {
				log.Fatalf("Failed to find HTML files: %v", err)
			}

			// Apply count limit for dry run as well
			if count > 0 && len(htmlFiles) > count {
				htmlFiles = htmlFiles[:count]
			}

			fmt.Printf("Dry run mode - would process %d HTML files in: %s\n", len(htmlFiles), processFolder)
			return
		}

		// Warning for count flag with specific file (similar to download command)
		if processFile != "" && count > 0 && verbose {
			fmt.Println("Warning: --count flag is ignored when processing a specific file")
		}

		if verbose {
			fmt.Printf("Processing HTML files for offline reading from %s\n", processFolder)
		}

		// Find HTML files to process
		htmlFiles, err := findHTMLFilesToProcess(processFolder, processFile)
		if err != nil {
			log.Fatalf("Failed to find HTML files: %v", err)
		}

		if len(htmlFiles) == 0 {
			if verbose {
				fmt.Println("No HTML files found to process")
			}
			return
		}

		if verbose {
			fmt.Printf("Found %d HTML files\n", len(htmlFiles))
		}

		// Apply count limit if specified (similar to download command)
		if count > 0 && len(htmlFiles) > count {
			htmlFiles = htmlFiles[:count]
			if verbose {
				fmt.Printf("Limited to %d files due to --count flag\n", count)
			}
		}

		if verbose {
			fmt.Printf("Processing %d HTML files\n", len(htmlFiles))
		}

		// Create the image downloader
		localizer := lib.NewImageDownloader(fetcher)

		// Process files
		bar := progressbar.NewOptions(len(htmlFiles),
			progressbar.OptionSetWidth(25),
			progressbar.OptionSetDescription("processing files"),
			progressbar.OptionShowCount())

		var processedCount int
		var totalImagesDownloaded int
		var totalImagesFailed int

		for _, htmlFile := range htmlFiles {
			select {
			case <-ctx.Done():
				log.Fatalln("context cancelled")
			default:
			}

			if verbose {
				fmt.Printf("\nProcessing file: %s\n", htmlFile)
			}

			// Convert HTML file to Post object
			post, err := convertHTMLFileToPost(htmlFile, processUrl)
			if err != nil {
				if verbose {
					fmt.Printf("Error converting HTML file %s: %v\n", htmlFile, err)
					fmt.Println("Skipping...")
				}
				bar.Add(1)
				continue
			}

			if verbose {
				fmt.Printf("Post title: %s\n", post.Title)
				fmt.Printf("Post slug: %s\n", post.Slug)
			}

			// Process the post with image download
			result, err := localizer.DownloadImages(ctx, post, processFolder)
			if err != nil {
				if verbose {
					fmt.Printf("Error downloading images for file %s: %v\n", htmlFile, err)
					fmt.Println("Skipping...")
				}
				bar.Add(1)
				continue
			}

			processedCount++
			totalImagesDownloaded += result.ImagesDownloaded
			totalImagesFailed += result.ImagesFailed
			bar.Add(1)

			if verbose {
				fmt.Printf("Successfully processed: %s\n", result.PostDirectory)
				fmt.Printf("Images downloaded: %d, failed: %d\n", result.ImagesDownloaded, result.ImagesFailed)
			}
		}

		if verbose {
			fmt.Printf("Processed %d files out of %d in %s\n", processedCount, len(htmlFiles), time.Since(startTime))
			fmt.Printf("Total images downloaded: %d, failed: %d\n", totalImagesDownloaded, totalImagesFailed)
		}
	},
}

// findHTMLFilesToProcess finds HTML files to process based on the folder and optional file parameter
func findHTMLFilesToProcess(folder, specificFile string) ([]string, error) {
	if specificFile != "" {
		// Process specific file
		if !strings.HasSuffix(specificFile, ".html") && !strings.HasSuffix(specificFile, ".HTML") {
			return nil, fmt.Errorf("file must be an HTML file: %s", specificFile)
		}

		filePath := filepath.Join(folder, specificFile)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return nil, fmt.Errorf("file does not exist: %s", filePath)
		}
		return []string{filePath}, nil
	}

	// Find all HTML files in folder
	pattern := filepath.Join(folder, "*.html")
	htmlFiles, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}

	// Also check for .HTML extension (case insensitive)
	patternUpper := filepath.Join(folder, "*.HTML")
	htmlFilesUpper, err := filepath.Glob(patternUpper)
	if err == nil {
		htmlFiles = append(htmlFiles, htmlFilesUpper...)
	}

	// Filter out files that are already in processed directories (index.html, original.html)
	var filteredFiles []string
	for _, file := range htmlFiles {
		basename := filepath.Base(file)
		if basename != "index.html" && basename != "original.html" {
			filteredFiles = append(filteredFiles, file)
		}
	}

	return filteredFiles, nil
}

// convertHTMLFileToPost converts an HTML file to a Post object
func convertHTMLFileToPost(htmlFilePath, baseURL string) (lib.Post, error) {
	// Read the HTML file
	content, err := os.ReadFile(htmlFilePath)
	if err != nil {
		return lib.Post{}, fmt.Errorf("failed to read HTML file: %w", err)
	}

	// Parse HTML to extract title and body
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(content)))
	if err != nil {
		return lib.Post{}, fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Extract title
	title := doc.Find("title").First().Text()
	if title == "" {
		title = doc.Find("h1").First().Text()
	}
	if title == "" {
		// Use filename as fallback
		basename := filepath.Base(htmlFilePath)
		title = strings.TrimSuffix(basename, filepath.Ext(basename))
	}

	// Extract body content - try to find main content area
	var bodyHTML string

	// Try common content selectors
	contentSelectors := []string{
		"article",
		".post-content",
		".content",
		"main",
		"body",
	}

	for _, selector := range contentSelectors {
		selection := doc.Find(selector).First()
		if selection.Length() > 0 {
			html, err := selection.Html()
			if err == nil && strings.TrimSpace(html) != "" {
				bodyHTML = html
				break
			}
		}
	}

	// If no content found, use the entire body
	if bodyHTML == "" {
		bodyHTML = string(content)
	}

	// Extract slug from filename
	basename := filepath.Base(htmlFilePath)
	filename := strings.TrimSuffix(basename, filepath.Ext(basename))

	// Try to extract slug from filename pattern (date_slug or just slug)
	slug := extractSlugFromFilename(filename)

	// Extract date from filename if present
	postDate := extractDateFromFilename(filename)

	// Construct canonical URL
	canonicalURL := ""
	if baseURL != "" && slug != "" {
		canonicalURL = fmt.Sprintf("%s/p/%s", strings.TrimSuffix(baseURL, "/"), slug)
	}

	return lib.Post{
		Title:        title,
		Slug:         slug,
		BodyHTML:     bodyHTML,
		PostDate:     postDate,
		CanonicalUrl: canonicalURL,
		Type:         "newsletter",
	}, nil
}

// extractSlugFromFilename extracts slug from filename patterns like "20231215_142030_my-post-slug" or "my-post-slug"
func extractSlugFromFilename(filename string) string {
	// Pattern for date prefix: YYYYMMDD_HHMMSS_slug
	datePattern := regexp.MustCompile(`^\d{8}_\d{6}_(.+)$`)
	if matches := datePattern.FindStringSubmatch(filename); len(matches) > 1 {
		return matches[1]
	}

	// If no date pattern, use the filename as slug
	return filename
}

// extractDateFromFilename extracts date from filename patterns like "20231215_142030_slug"
func extractDateFromFilename(filename string) string {
	// Pattern for date prefix: YYYYMMDD_HHMMSS
	datePattern := regexp.MustCompile(`^(\d{8}_\d{6})_`)
	if matches := datePattern.FindStringSubmatch(filename); len(matches) > 1 {
		dateStr := matches[1]
		// Convert to RFC3339 format: YYYYMMDD_HHMMSS -> YYYY-MM-DDTHH:MM:SSZ
		if len(dateStr) == 15 { // YYYYMMDD_HHMMSS
			year := dateStr[0:4]
			month := dateStr[4:6]
			day := dateStr[6:8]
			hour := dateStr[9:11]
			minute := dateStr[11:13]
			second := dateStr[13:15]
			return fmt.Sprintf("%s-%s-%sT%s:%s:%sZ", year, month, day, hour, minute, second)
		}
	}

	// If no date found, return current time
	return time.Now().Format(time.RFC3339)
}

func init() {
	postProcessCmd.AddCommand(offlineCmd)
}
