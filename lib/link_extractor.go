package lib

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"
)

// DiscoveredLink represents a discovered Substack link with metadata
type DiscoveredLink struct {
	URL        string // The discovered Substack post URL
	SourceFile string // The file where this link was found
	Author     string // The Substack author (extracted from URL)
	PostSlug   string // The post slug (extracted from URL)
}

// LinkExtractor handles the extraction of Substack links from HTML content
type LinkExtractor struct {
	// Compiled regex for matching Substack post URLs
	substackPostRegex *regexp.Regexp
}

// NewLinkExtractor creates a new LinkExtractor instance
func NewLinkExtractor() *LinkExtractor {
	// Regex pattern to match Substack post URLs: https://[author].substack.com/p/[post-slug]
	// This is flexible to handle various subdomains and optional www
	pattern := `https?://(?:www\.)?([a-zA-Z0-9\-_]+)\.substack\.com/p/([a-zA-Z0-9\-_]+)(?:\?[^"'\s>]*)?`
	regex := regexp.MustCompile(pattern)

	return &LinkExtractor{
		substackPostRegex: regex,
	}
}

// ScanDirectory scans a directory for files with the specified format and extracts Substack links
func (le *LinkExtractor) ScanDirectory(ctx context.Context, dirPath string, format string) ([]DiscoveredLink, error) {
	// Validate format
	validFormats := []string{"html", "md", "txt"}
	isValidFormat := false
	for _, f := range validFormats {
		if format == f {
			isValidFormat = true
			break
		}
	}
	if !isValidFormat {
		return nil, fmt.Errorf("invalid format '%s'. Valid options are: html, md, txt", format)
	}

	// Find all files with the specified format
	files, err := le.findFiles(dirPath, format)
	if err != nil {
		return nil, fmt.Errorf("failed to find files: %w", err)
	}

	if len(files) == 0 {
		return []DiscoveredLink{}, nil
	}

	// Extract links from all files concurrently
	return le.extractLinksFromFiles(ctx, files)
}

// ScanSingleFile scans a single file for Substack links
func (le *LinkExtractor) ScanSingleFile(ctx context.Context, filePath string) ([]DiscoveredLink, error) {
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file does not exist: %s", filePath)
	}

	return le.extractLinksFromFile(ctx, filePath)
}

// findFiles recursively finds all files with the specified extension in the directory
func (le *LinkExtractor) findFiles(dirPath string, format string) ([]string, error) {
	var files []string
	extension := "." + format

	err := filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		if strings.HasSuffix(strings.ToLower(path), extension) {
			files = append(files, path)
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

// extractLinksFromFiles processes multiple files concurrently to extract links
func (le *LinkExtractor) extractLinksFromFiles(ctx context.Context, files []string) ([]DiscoveredLink, error) {
	// Use a worker pool pattern similar to extractor.go
	workerCount := 10
	if len(files) < workerCount {
		workerCount = len(files)
	}

	// Channels for coordination
	fileCh := make(chan string, len(files))
	resultCh := make(chan []DiscoveredLink, len(files))
	errorCh := make(chan error, len(files))

	// Fill the file channel
	for _, file := range files {
		fileCh <- file
	}
	close(fileCh)

	// Start workers
	var wg sync.WaitGroup
	wg.Add(workerCount)

	for i := 0; i < workerCount; i++ {
		go func() {
			defer wg.Done()

			for file := range fileCh {
				select {
				case <-ctx.Done():
					errorCh <- ctx.Err()
					return
				default:
					links, err := le.extractLinksFromFile(ctx, file)
					if err != nil {
						errorCh <- fmt.Errorf("error processing file %s: %w", file, err)
						return
					}
					resultCh <- links
				}
			}
		}()
	}

	// Close channels when workers finish
	go func() {
		wg.Wait()
		close(resultCh)
		close(errorCh)
	}()

	// Collect results
	var allLinks []DiscoveredLink
	var errors []error

	for {
		select {
		case links, ok := <-resultCh:
			if !ok {
				resultCh = nil
			} else {
				allLinks = append(allLinks, links...)
			}
		case err, ok := <-errorCh:
			if !ok {
				errorCh = nil
			} else {
				errors = append(errors, err)
			}
		}

		if resultCh == nil && errorCh == nil {
			break
		}
	}

	// Return first error if any occurred
	if len(errors) > 0 {
		return nil, errors[0]
	}

	return allLinks, nil
}

// extractLinksFromFile extracts Substack links from a single file
func (le *LinkExtractor) extractLinksFromFile(ctx context.Context, filePath string) ([]DiscoveredLink, error) {
	// Read file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Check context cancellation
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Determine file format and extract links accordingly
	fileExt := strings.ToLower(filepath.Ext(filePath))

	switch fileExt {
	case ".html":
		return le.extractLinksFromHTML(string(content), filePath)
	case ".md", ".txt":
		return le.extractLinksFromText(string(content), filePath)
	default:
		return nil, fmt.Errorf("unsupported file format: %s", fileExt)
	}
}

// extractLinksFromHTML extracts Substack links from HTML content using goquery
func (le *LinkExtractor) extractLinksFromHTML(htmlContent string, sourceFile string) ([]DiscoveredLink, error) {
	// Parse HTML with goquery
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	var links []DiscoveredLink
	linkMap := make(map[string]bool) // To avoid duplicates

	// Find all anchor tags with href attributes
	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}

		// Check if this is a Substack post URL
		if discoveredLink := le.parseSubstackURL(href, sourceFile); discoveredLink != nil {
			// Avoid duplicates
			if !linkMap[discoveredLink.URL] {
				links = append(links, *discoveredLink)
				linkMap[discoveredLink.URL] = true
			}
		}
	})

	// Also search in plain text content for URLs (in case they're not in anchor tags)
	textLinks, err := le.extractLinksFromText(doc.Text(), sourceFile)
	if err != nil {
		return nil, fmt.Errorf("failed to extract links from text content: %w", err)
	}
	for _, link := range textLinks {
		if !linkMap[link.URL] {
			links = append(links, link)
			linkMap[link.URL] = true
		}
	}

	return links, nil
}

// extractLinksFromText extracts Substack links from plain text content using regex
func (le *LinkExtractor) extractLinksFromText(textContent string, sourceFile string) ([]DiscoveredLink, error) {
	var links []DiscoveredLink
	linkMap := make(map[string]bool) // To avoid duplicates

	// Find all Substack URLs using regex
	matches := le.substackPostRegex.FindAllString(textContent, -1)

	for _, match := range matches {
		if discoveredLink := le.parseSubstackURL(match, sourceFile); discoveredLink != nil {
			// Avoid duplicates
			if !linkMap[discoveredLink.URL] {
				links = append(links, *discoveredLink)
				linkMap[discoveredLink.URL] = true
			}
		}
	}

	return links, nil
}

// parseSubstackURL parses a URL string and returns a DiscoveredLink if it's a valid Substack post URL
func (le *LinkExtractor) parseSubstackURL(urlStr string, sourceFile string) *DiscoveredLink {
	// Clean up the URL (remove any trailing punctuation that might have been captured)
	urlStr = strings.TrimRight(urlStr, ".,!?;)")

	// Check if it matches our Substack pattern
	matches := le.substackPostRegex.FindStringSubmatch(urlStr)
	if len(matches) != 3 {
		return nil
	}

	author := matches[1]
	postSlug := matches[2]

	// Normalize the URL (ensure it's https and properly formatted)
	normalizedURL := fmt.Sprintf("https://%s.substack.com/p/%s", author, postSlug)

	return &DiscoveredLink{
		URL:        normalizedURL,
		SourceFile: sourceFile,
		Author:     author,
		PostSlug:   postSlug,
	}
}

// GetUniqueAuthors returns a list of unique authors from the discovered links
func GetUniqueAuthors(links []DiscoveredLink) []string {
	authorMap := make(map[string]bool)
	var authors []string

	for _, link := range links {
		if !authorMap[link.Author] {
			authors = append(authors, link.Author)
			authorMap[link.Author] = true
		}
	}

	return authors
}
