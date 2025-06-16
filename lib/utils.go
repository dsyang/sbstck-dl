package lib

import (
	"fmt"
	"path/filepath"
	"time"
)

// FilterExistingPosts filters out URLs for posts that already exist as files.
func FilterExistingPosts(urls []string, outputFolder string, format string) ([]string, error) {
	var filteredURLs []string

	for _, url := range urls {
		// Extract slug from URL for filename construction
		slug := extractSlugFromURL(url)
		if slug == "" {
			// If we can't extract slug, include the URL (better to download than skip)
			filteredURLs = append(filteredURLs, url)
			continue
		}

		// Try to construct possible filenames with different date formats
		// Since we don't have the exact date, we'll check if any file with this slug exists
		pattern := filepath.Join(outputFolder, fmt.Sprintf("*_%s.%s", slug, format))
		matches, err := filepath.Glob(pattern)
		if err != nil {
			// If there's an error with glob, include the URL
			filteredURLs = append(filteredURLs, url)
			continue
		}

		// If no matches found, include the URL
		if len(matches) == 0 {
			filteredURLs = append(filteredURLs, url)
		}
		// If matches found, skip this URL (file already exists)
	}

	return filteredURLs, nil
}

// extractSlugFromURL extracts the slug from a Substack post URL.
// Example: https://example.substack.com/p/my-post-slug -> my-post-slug
func extractSlugFromURL(url string) string {
	// Find the last occurrence of "/p/"
	pIndex := lastIndex(url, "/p/")
	if pIndex == -1 {
		return ""
	}

	// Extract everything after "/p/"
	slug := url[pIndex+3:]

	// Remove any query parameters or fragments
	if qIndex := firstIndex(slug, "?"); qIndex != -1 {
		slug = slug[:qIndex]
	}
	if fIndex := firstIndex(slug, "#"); fIndex != -1 {
		slug = slug[:fIndex]
	}

	return slug
}

// convertDateTime converts a datetime string to the format used in filenames.
// This is a duplicate of the function in cmd/download.go, but placed here for reusability.
func convertDateTime(datetime string) string {
	// Parse the datetime string
	parsedTime, err := time.Parse(time.RFC3339, datetime)
	if err != nil {
		// Return an empty string if parsing fails
		return ""
	}

	// Format the datetime to the desired format
	formattedDateTime := fmt.Sprintf("%d%02d%02d_%02d%02d%02d",
		parsedTime.Year(), parsedTime.Month(), parsedTime.Day(),
		parsedTime.Hour(), parsedTime.Minute(), parsedTime.Second())

	return formattedDateTime
}

// Helper functions
func lastIndex(s, substr string) int {
	idx := -1
	for {
		i := indexOf(s[idx+1:], substr)
		if i == -1 {
			break
		}
		idx += i + 1
	}
	return idx
}

func firstIndex(s, substr string) int {
	return indexOf(s, substr)
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}