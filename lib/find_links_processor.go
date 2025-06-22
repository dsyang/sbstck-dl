package lib

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// FindLinksProcessor handles the processing of HTML files to extract Substack links
type FindLinksProcessor struct {
	substackURL *url.URL
	folder      string
}

// NewFindLinksProcessor creates a new FindLinksProcessor instance
func NewFindLinksProcessor(substackURL, folder string) (*FindLinksProcessor, error) {
	parsedURL, err := parseAndValidateSubstackURL(substackURL)
	if err != nil {
		return nil, fmt.Errorf("invalid Substack URL: %w", err)
	}

	if _, err := os.Stat(folder); os.IsNotExist(err) {
		return nil, fmt.Errorf("folder does not exist: %s", folder)
	}

	return &FindLinksProcessor{
		substackURL: parsedURL,
		folder:      folder,
	}, nil
}

// ProcessingOptions contains options for processing files
type ProcessingOptions struct {
	SpecificFile string
	Count        int
	ShowMissing  bool
}

// ProcessingResult contains the results of processing
type ProcessingResult struct {
	TotalFiles    int
	TotalLinks    int
	UniqueLinks   []string
	LinkSources   map[string][]string // maps URL to list of files containing it
	MissingLinks  []string            // links that don't correspond to existing files
	FilteredCount int                 // number of links filtered out when ShowMissing is true
}

// ProcessFiles processes HTML files and extracts Substack links
func (pp *FindLinksProcessor) ProcessFiles(options ProcessingOptions) (*ProcessingResult, error) {
	filesToProcess, err := pp.findFilesToProcess(options.SpecificFile)
	if err != nil {
		return nil, fmt.Errorf("error finding files to process: %w", err)
	}

	if len(filesToProcess) == 0 {
		return &ProcessingResult{}, nil
	}

	// Apply count limit if specified
	if options.Count > 0 && len(filesToProcess) > options.Count {
		filesToProcess = filesToProcess[:options.Count]
	}

	// Process files and extract links
	allLinks := make(map[string][]string) // map of URL to list of files containing it
	uniqueLinks := make(map[string]bool)  // set of unique URLs
	totalLinks := 0

	for _, filePath := range filesToProcess {
		links, err := pp.extractSubstackLinks(filePath)
		if err != nil {
			// Continue processing other files even if one fails
			continue
		}

		for _, link := range links {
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

	// Convert unique links to slice for easier handling
	uniqueLinksSlice := make([]string, 0, len(uniqueLinks))
	for link := range uniqueLinks {
		uniqueLinksSlice = append(uniqueLinksSlice, link)
	}

	result := &ProcessingResult{
		TotalFiles:    len(filesToProcess),
		TotalLinks:    totalLinks,
		UniqueLinks:   uniqueLinksSlice,
		LinkSources:   allLinks,
		MissingLinks:  uniqueLinksSlice, // default to all links
		FilteredCount: 0,
	}

	// Filter out existing files if ShowMissing is enabled
	if options.ShowMissing {
		missingLinks := make([]string, 0)
		for _, link := range uniqueLinksSlice {
			if !pp.linkCorrespondsToExistingFile(link) {
				missingLinks = append(missingLinks, link)
			}
		}
		result.MissingLinks = missingLinks
		result.FilteredCount = len(uniqueLinksSlice) - len(missingLinks)
	}

	return result, nil
}

// findFilesToProcess determines which files to process based on options
func (pp *FindLinksProcessor) findFilesToProcess(specificFile string) ([]string, error) {
	if specificFile != "" {
		// Process specific file
		filePath := filepath.Join(pp.folder, specificFile)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return nil, fmt.Errorf("file does not exist: %s", filePath)
		}
		return []string{filePath}, nil
	}

	// Process all HTML files in folder
	return findHTMLFiles(pp.folder)
}

// extractSubstackLinks extracts all Substack post links from an HTML file that match the target Substack URL
func (pp *FindLinksProcessor) extractSubstackLinks(filePath string) ([]string, error) {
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
			linkURL.Host = pp.substackURL.Host
			linkURL.Scheme = pp.substackURL.Scheme
		}

		// Check if this is a Substack post link for our target domain
		if linkURL.Host == pp.substackURL.Host && strings.Contains(linkURL.Path, "/p/") {
			sanitizedURL := sanitizeSubstackPostURL(linkURL)
			if sanitizedURL != "" {
				links = append(links, sanitizedURL)
			}
		}
	})

	return links, nil
}

// linkCorrespondsToExistingFile checks if a Substack URL corresponds to an existing file in the folder
func (pp *FindLinksProcessor) linkCorrespondsToExistingFile(linkURL string) bool {
	// Extract slug from the URL
	slug := extractSlugFromURL(linkURL)
	if slug == "" {
		return false
	}

	// Check for files matching the pattern *_{slug}.{format}
	// Common formats are html, md, txt
	formats := []string{"html", "md", "txt"}

	for _, format := range formats {
		pattern := filepath.Join(pp.folder, fmt.Sprintf("*_%s.%s", slug, format))
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		if len(matches) > 0 {
			return true
		}
	}

	return false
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
