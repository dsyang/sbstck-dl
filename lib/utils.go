package lib

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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

// FilterExistingPostsWithImages filters out URLs for posts that already exist as directories with images.
// This function checks for the directory structure created by the image downloader:
// <date_prefix_post-name>/index.html and <date_prefix_post-name>/images/
func FilterExistingPostsWithImages(urls []string, outputFolder string) ([]string, error) {
	var filteredURLs []string

	for _, url := range urls {
		// Extract slug from URL for directory name construction
		slug := extractSlugFromURL(url)
		if slug == "" {
			// If we can't extract slug, include the URL (better to download than skip)
			filteredURLs = append(filteredURLs, url)
			continue
		}

		// Look for directories that might match this slug
		// Directory names now follow the pattern: YYYYMMDD_HHMMSS_slug_or_title
		// We use a glob pattern to match any date prefix with this slug
		pattern := filepath.Join(outputFolder, fmt.Sprintf("*_%s", slug))
		matches, err := filepath.Glob(pattern)
		if err != nil {
			// If there's an error with glob, include the URL
			filteredURLs = append(filteredURLs, url)
			continue
		}

		// Check if any of the matches is actually a valid post directory
		exists := false
		for _, match := range matches {
			if info, err := os.Stat(match); err == nil && info.IsDir() {
				indexPath := filepath.Join(match, "index.html")
				if _, err := os.Stat(indexPath); err == nil {
					exists = true
					break
				}
			}
		}

		// If no matching directory found, include the URL
		if !exists {
			filteredURLs = append(filteredURLs, url)
		}
		// If directory exists, skip this URL
	}

	return filteredURLs, nil
}

// FilterExistingHTMLFiles filters out HTML files that would create directories that already exist.
// This function is used by the post-process offline command to skip already processed HTML files.
func FilterExistingHTMLFiles(htmlFiles []string, outputFolder string, baseURL string) ([]string, error) {
	var filteredFiles []string

	for _, htmlFile := range htmlFiles {
		// Extract the expected directory name for this HTML file
		basename := filepath.Base(htmlFile)
		filename := strings.TrimSuffix(basename, filepath.Ext(basename))

		// Extract slug from filename using the same logic as post-process offline
		slug := ExtractSlugFromFilename(filename)

		// Extract date from filename if present
		postDate := ExtractDateFromFilename(filename)

		// Generate expected directory name using the same logic as ImageDownloader.createPostDirectory
		dirName := slug
		if dirName == "" {
			// Fallback to filename if slug is empty
			dirName = filename
		}

		// Sanitize the directory name
		dirName = sanitizeFilename(dirName)

		// Add date prefix if available
		datePrefix := ConvertDateTime(postDate)
		if datePrefix != "" {
			dirName = fmt.Sprintf("%s_%s", datePrefix, dirName)
		}

		// Check if directory already exists and contains index.html
		expectedDir := filepath.Join(outputFolder, dirName)
		if dirExists, err := checkPostDirectoryExists(expectedDir); err != nil {
			// If there's an error checking, include the file (better to process than skip)
			filteredFiles = append(filteredFiles, htmlFile)
			continue
		} else if !dirExists {
			// Directory doesn't exist, include the file
			filteredFiles = append(filteredFiles, htmlFile)
		}
		// If directory exists, skip this file (already processed)
	}

	return filteredFiles, nil
}

// checkPostDirectoryExists checks if a post directory exists and contains index.html
func checkPostDirectoryExists(dirPath string) (bool, error) {
	// Check if directory exists
	if info, err := os.Stat(dirPath); err != nil {
		if os.IsNotExist(err) {
			return false, nil // Directory doesn't exist
		}
		return false, err // Other error
	} else if !info.IsDir() {
		return false, nil // Path exists but is not a directory
	}

	// Check if index.html exists in the directory
	indexPath := filepath.Join(dirPath, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		if os.IsNotExist(err) {
			return false, nil // Directory exists but no index.html
		}
		return false, err // Other error
	}

	return true, nil // Directory exists and contains index.html
}

// ExtractSlugFromFilename extracts slug from filename patterns like "20231215_142030_my-post-slug" or "my-post-slug"
// This is exported so it can be used by the post-process offline command and other utilities
func ExtractSlugFromFilename(filename string) string {
	// Pattern for date prefix: YYYYMMDD_HHMMSS_slug
	datePattern := regexp.MustCompile(`^\d{8}_\d{6}_(.+)$`)
	if matches := datePattern.FindStringSubmatch(filename); len(matches) > 1 {
		return matches[1]
	}

	// If no date pattern, use the filename as slug
	return filename
}

// ExtractDateFromFilename extracts date from filename patterns like "20231215_142030_slug"
// This is exported so it can be used by the post-process offline command and other utilities
func ExtractDateFromFilename(filename string) string {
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

// sanitizeFilename removes or replaces characters that are not safe for filenames.
// This is a duplicate of the function in image_localizer.go for reusability.
func sanitizeFilename(filename string) string {
	// Replace problematic characters with underscores
	reg := regexp.MustCompile(`[<>:"/\\|?*\r\n\t]`)
	filename = reg.ReplaceAllString(filename, "_")

	// Remove any leading/trailing spaces and dots
	filename = strings.Trim(filename, " .")

	// Limit length to 100 characters
	if len(filename) > 100 {
		filename = filename[:100]
	}

	// Ensure it's not empty
	if filename == "" {
		filename = "untitled"
	}

	return filename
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

// ConvertDateTime converts a datetime string to the format used in filenames.
// This function is used by both the download and download-with-images commands.
func ConvertDateTime(datetime string) string {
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
