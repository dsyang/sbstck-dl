package lib

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// DownloadedPost represents a post that has already been downloaded
type DownloadedPost struct {
	FilePath   string // Full path to the downloaded file
	Slug       string // Post slug extracted from filename
	Format     string // File format (html, md, txt)
	DatePrefix string // Date prefix from filename (YYYYMMDD_HHMMSS)
}

// PostTracker tracks downloaded posts and can detect duplicates
type PostTracker struct {
	// Map from slug to downloaded post information
	downloadedPosts map[string]DownloadedPost
	// Directory being tracked
	outputFolder string
	// Format being tracked
	format string
	// Mutex for thread-safe access
	mutex sync.RWMutex
}

// NewPostTracker creates a new PostTracker instance
func NewPostTracker(outputFolder string, format string) *PostTracker {
	return &PostTracker{
		downloadedPosts: make(map[string]DownloadedPost),
		outputFolder:    outputFolder,
		format:          format,
	}
}

// BuildIndex scans the output directory and builds an index of existing downloaded posts
func (pt *PostTracker) BuildIndex(ctx context.Context) error {
	pt.mutex.Lock()
	defer pt.mutex.Unlock()

	// Clear existing index
	pt.downloadedPosts = make(map[string]DownloadedPost)

	// File pattern to match downloaded posts: *_<slug>.<format>
	pattern := filepath.Join(pt.outputFolder, fmt.Sprintf("*.%s", pt.format))

	// Find all files matching the pattern
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("failed to scan directory %s: %w", pt.outputFolder, err)
	}

	// Process each file
	for _, filePath := range matches {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Verify file exists and is not a directory
		if info, err := os.Stat(filePath); err != nil || info.IsDir() {
			continue
		}

		// Extract slug and date prefix from filename
		fileName := filepath.Base(filePath)
		slug, datePrefix := pt.extractSlugAndDateFromFilename(fileName)

		if slug != "" {
			pt.downloadedPosts[slug] = DownloadedPost{
				FilePath:   filePath,
				Slug:       slug,
				Format:     pt.format,
				DatePrefix: datePrefix,
			}
		}
	}

	return nil
}

// IsPostDownloaded checks if a post with the given URL slug is already downloaded
func (pt *PostTracker) IsPostDownloaded(url string) bool {
	pt.mutex.RLock()
	defer pt.mutex.RUnlock()

	slug := extractSlugFromURL(url)
	if slug == "" {
		return false
	}

	_, exists := pt.downloadedPosts[slug]
	return exists
}

// GetDownloadedPost returns information about a downloaded post by URL
func (pt *PostTracker) GetDownloadedPost(url string) (DownloadedPost, bool) {
	pt.mutex.RLock()
	defer pt.mutex.RUnlock()

	slug := extractSlugFromURL(url)
	if slug == "" {
		return DownloadedPost{}, false
	}

	post, exists := pt.downloadedPosts[slug]
	return post, exists
}

// GetDownloadedPostBySlug returns information about a downloaded post by slug
func (pt *PostTracker) GetDownloadedPostBySlug(slug string) (DownloadedPost, bool) {
	pt.mutex.RLock()
	defer pt.mutex.RUnlock()

	post, exists := pt.downloadedPosts[slug]
	return post, exists
}

// FilterDiscoveredLinks filters out discovered links that correspond to already downloaded posts
func (pt *PostTracker) FilterDiscoveredLinks(links []DiscoveredLink) ([]DiscoveredLink, []DiscoveredLink) {
	pt.mutex.RLock()
	defer pt.mutex.RUnlock()

	var newLinks []DiscoveredLink
	var existingLinks []DiscoveredLink

	for _, link := range links {
		if _, exists := pt.downloadedPosts[link.PostSlug]; exists {
			existingLinks = append(existingLinks, link)
		} else {
			newLinks = append(newLinks, link)
		}
	}

	return newLinks, existingLinks
}

// FilterDiscoveredURLs filters out URLs that correspond to already downloaded posts
// This function is compatible with the existing FilterExistingPosts functionality
func (pt *PostTracker) FilterDiscoveredURLs(urls []string) ([]string, []string) {
	pt.mutex.RLock()
	defer pt.mutex.RUnlock()

	var newURLs []string
	var existingURLs []string

	for _, url := range urls {
		slug := extractSlugFromURL(url)
		if slug == "" {
			// If we can't extract slug, treat as new (safer to include than skip)
			newURLs = append(newURLs, url)
			continue
		}

		if _, exists := pt.downloadedPosts[slug]; exists {
			existingURLs = append(existingURLs, url)
		} else {
			newURLs = append(newURLs, url)
		}
	}

	return newURLs, existingURLs
}

// GetStats returns statistics about tracked posts
func (pt *PostTracker) GetStats() PostTrackerStats {
	pt.mutex.RLock()
	defer pt.mutex.RUnlock()

	return PostTrackerStats{
		TotalDownloaded: len(pt.downloadedPosts),
		OutputFolder:    pt.outputFolder,
		Format:          pt.format,
	}
}

// GetAllDownloadedPosts returns a slice of all downloaded posts
func (pt *PostTracker) GetAllDownloadedPosts() []DownloadedPost {
	pt.mutex.RLock()
	defer pt.mutex.RUnlock()

	posts := make([]DownloadedPost, 0, len(pt.downloadedPosts))
	for _, post := range pt.downloadedPosts {
		posts = append(posts, post)
	}

	return posts
}

// PostTrackerStats contains statistics about the post tracker
type PostTrackerStats struct {
	TotalDownloaded int    // Total number of downloaded posts tracked
	OutputFolder    string // Directory being tracked
	Format          string // Format being tracked
}

// extractSlugAndDateFromFilename extracts the slug and date prefix from a filename
// Expected format: YYYYMMDD_HHMMSS_<slug>.<format>
func (pt *PostTracker) extractSlugAndDateFromFilename(fileName string) (slug string, datePrefix string) {
	// Remove file extension
	name := strings.TrimSuffix(fileName, "."+pt.format)

	// If name is empty after removing extension, return empty
	if name == "" {
		return "", ""
	}

	// Find the pattern: <date>_<slug>
	// Date format is YYYYMMDD_HHMMSS (15 characters)
	if len(name) < 16 { // 15 chars for date + at least 1 for underscore
		// If filename is too short to contain date prefix, treat entire name as slug
		return name, ""
	}

	// Extract potential date prefix (first 15 characters)
	potentialDate := name[:15]

	// Validate date format (YYYYMMDD_HHMMSS)
	if len(potentialDate) == 15 && potentialDate[8] == '_' {
		// Check if it looks like a valid date format
		if isValidDateFormat(potentialDate) {
			// Check if there's an underscore after the date
			if len(name) > 15 && name[15] == '_' {
				slug = name[16:] // Everything after YYYYMMDD_HHMMSS_
				datePrefix = potentialDate
				return slug, datePrefix
			}
		}
	}

	// If date format doesn't match, treat entire name as slug
	return name, ""
}

// isValidDateFormat checks if a string matches the YYYYMMDD_HHMMSS format
func isValidDateFormat(dateStr string) bool {
	if len(dateStr) != 15 {
		return false
	}

	// Check format: YYYYMMDD_HHMMSS
	for i, char := range dateStr {
		if i == 8 {
			if char != '_' {
				return false
			}
		} else {
			if char < '0' || char > '9' {
				return false
			}
		}
	}

	return true
}

// URLToExpectedPath converts a Substack URL to the expected file path using existing logic
// This function simulates the makePath behavior but without needing the full Post object
func URLToExpectedPath(url string, outputFolder string, format string) string {
	slug := extractSlugFromURL(url)
	if slug == "" {
		return ""
	}

	// We can't determine the exact date prefix without downloading the post,
	// so this returns a pattern that can be used with glob matching
	return filepath.Join(outputFolder, fmt.Sprintf("*_%s.%s", slug, format))
}

// URLToExpectedFilename converts a Substack URL to the expected filename pattern
func URLToExpectedFilename(url string, format string) string {
	slug := extractSlugFromURL(url)
	if slug == "" {
		return ""
	}

	// Return pattern that can be used for glob matching
	return fmt.Sprintf("*_%s.%s", slug, format)
}

// IsCompatibleWithFilterExistingPosts checks if this PostTracker is compatible
// with the existing FilterExistingPosts function behavior
func (pt *PostTracker) IsCompatibleWithFilterExistingPosts(urls []string) ([]string, error) {
	// Use the existing FilterExistingPosts function for comparison
	filteredByExisting, err := FilterExistingPosts(urls, pt.outputFolder, pt.format)
	if err != nil {
		return nil, err
	}

	// Filter using our PostTracker
	newURLs, _ := pt.FilterDiscoveredURLs(urls)

	// Both should return the same results for compatibility
	if len(filteredByExisting) != len(newURLs) {
		return nil, fmt.Errorf("compatibility check failed: FilterExistingPosts returned %d URLs, PostTracker returned %d URLs",
			len(filteredByExisting), len(newURLs))
	}

	return filteredByExisting, nil
}
