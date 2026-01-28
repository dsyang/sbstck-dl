package lib

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// LocalizeImagesProcessor handles rewriting HTML to reference local images
type LocalizeImagesProcessor struct {
	folder string
}

// NewLocalizeImagesProcessor creates a new LocalizeImagesProcessor instance
func NewLocalizeImagesProcessor(folder string) (*LocalizeImagesProcessor, error) {
	if _, err := os.Stat(folder); os.IsNotExist(err) {
		return nil, fmt.Errorf("folder does not exist: %s", folder)
	}

	return &LocalizeImagesProcessor{
		folder: folder,
	}, nil
}

// LocalizeImagesOptions contains options for localizing images
type LocalizeImagesOptions struct {
	SpecificFile string
	Count        int
	OutputDir    string
}

// LocalizeImagesResult contains the results of localizing images
type LocalizeImagesResult struct {
	TotalFiles     int
	ProcessedFiles int
	TotalURLsFound int
	URLsLocalized  int
	ProcessedPosts []string // directories processed
}

// ProcessFiles processes HTML files to localize image references
func (lip *LocalizeImagesProcessor) ProcessFiles(options LocalizeImagesOptions) (*LocalizeImagesResult, error) {
	postDirs, err := lip.findPostDirectories(options.SpecificFile)
	if err != nil {
		return nil, fmt.Errorf("error finding post directories: %w", err)
	}

	if len(postDirs) == 0 {
		return &LocalizeImagesResult{
			TotalFiles: 0,
		}, nil
	}

	// Apply count limit if specified
	if options.Count > 0 && len(postDirs) > options.Count {
		postDirs = postDirs[:options.Count]
	}

	result := &LocalizeImagesResult{
		TotalFiles:     len(postDirs),
		ProcessedFiles: 0,
		TotalURLsFound: 0,
		URLsLocalized:  0,
		ProcessedPosts: make([]string, 0),
	}

	for _, postDir := range postDirs {
		indexPath := filepath.Join(postDir, "index.html")
		imagesDir := filepath.Join(postDir, "images")

		// Check if images directory exists
		if _, err := os.Stat(imagesDir); os.IsNotExist(err) {
			continue
		}

		// Build local image mapping
		localImages, err := lip.buildLocalImageMapping(imagesDir)
		if err != nil {
			continue
		}

		if len(localImages) == 0 {
			continue
		}

		// Process the HTML file
		urlsFound, urlsLocalized, err := lip.processHTMLFile(indexPath, localImages)
		if err != nil {
			continue
		}

		result.ProcessedFiles++
		result.TotalURLsFound += urlsFound
		result.URLsLocalized += urlsLocalized
		result.ProcessedPosts = append(result.ProcessedPosts, postDir)
	}

	return result, nil
}

// findPostDirectories finds directories containing index.html files
func (lip *LocalizeImagesProcessor) findPostDirectories(specificFile string) ([]string, error) {
	if specificFile != "" {
		// If specific file is provided, determine its directory
		specificPath := filepath.Join(lip.folder, specificFile)

		// Check if it's a directory
		info, err := os.Stat(specificPath)
		if err != nil {
			return nil, fmt.Errorf("path does not exist: %s", specificPath)
		}

		if info.IsDir() {
			// Check for index.html in the directory
			indexPath := filepath.Join(specificPath, "index.html")
			if _, err := os.Stat(indexPath); os.IsNotExist(err) {
				return nil, fmt.Errorf("no index.html found in directory: %s", specificPath)
			}
			return []string{specificPath}, nil
		}

		// If it's a file, use its parent directory
		parentDir := filepath.Dir(specificPath)
		return []string{parentDir}, nil
	}

	// Find all directories containing index.html
	var postDirs []string

	entries, err := os.ReadDir(lip.folder)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		dirPath := filepath.Join(lip.folder, entry.Name())
		indexPath := filepath.Join(dirPath, "index.html")

		if _, err := os.Stat(indexPath); err == nil {
			postDirs = append(postDirs, dirPath)
		}
	}

	return postDirs, nil
}

// buildLocalImageMapping builds a map from original filename (without hash prefix) to local path
func (lip *LocalizeImagesProcessor) buildLocalImageMapping(imagesDir string) (map[string]string, error) {
	mapping := make(map[string]string)

	entries, err := os.ReadDir(imagesDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filename := entry.Name()

		// Extract the original filename (part after first underscore)
		// Format is: {hash}_{original_filename}
		originalFilename := extractOriginalFilename(filename)
		if originalFilename != "" {
			// Store both the full local path and the relative path
			mapping[originalFilename] = filepath.Join("images", filename)
		}

		// Also store by full filename for direct matches
		mapping[filename] = filepath.Join("images", filename)
	}

	return mapping, nil
}

// extractOriginalFilename extracts the original filename from a hash-prefixed filename
// Format: {8-char-hash}_{original_filename}
func extractOriginalFilename(filename string) string {
	// Check if filename matches the pattern: 8 hex chars + underscore + rest
	if len(filename) < 10 {
		return ""
	}

	// Find the first underscore after potential hash prefix
	underscoreIdx := strings.Index(filename, "_")
	if underscoreIdx == -1 || underscoreIdx < 6 || underscoreIdx > 10 {
		return ""
	}

	// Check if prefix looks like a hash (hex characters)
	prefix := filename[:underscoreIdx]
	if !isHexString(prefix) {
		return ""
	}

	return filename[underscoreIdx+1:]
}

// isHexString checks if a string contains only hexadecimal characters
func isHexString(s string) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// processHTMLFile processes a single HTML file to localize image URLs
func (lip *LocalizeImagesProcessor) processHTMLFile(htmlPath string, localImages map[string]string) (urlsFound, urlsLocalized int, err error) {
	content, err := os.ReadFile(htmlPath)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to read HTML file: %w", err)
	}

	htmlContent := string(content)
	originalContent := htmlContent

	// Find and replace remote image URLs
	urlsFound, urlsLocalized, htmlContent = lip.localizeImageURLs(htmlContent, localImages)

	// Only write if content changed
	if htmlContent != originalContent {
		if err := os.WriteFile(htmlPath, []byte(htmlContent), 0644); err != nil {
			return urlsFound, urlsLocalized, fmt.Errorf("failed to write HTML file: %w", err)
		}
	}

	return urlsFound, urlsLocalized, nil
}

// localizeImageURLs finds remote image URLs and replaces them with local paths
func (lip *LocalizeImagesProcessor) localizeImageURLs(htmlContent string, localImages map[string]string) (urlsFound, urlsLocalized int, result string) {
	result = htmlContent

	// Pattern to match Substack CDN image URLs
	// Examples:
	// - https://substackcdn.com/image/fetch/w_424,c_limit,f_webp,q_auto:good,fl_progressive:steep/https%3A%2F%2Fsubstack-post-media.s3.amazonaws.com%2Fpublic%2Fimages%2F...
	// - https://substack-post-media.s3.amazonaws.com/public/images/...
	substackCDNPattern := regexp.MustCompile(`https://substackcdn\.com/image/fetch/[^"'\s]+`)
	substackS3Pattern := regexp.MustCompile(`https://substack-post-media\.s3\.amazonaws\.com/public/images/[^"'\s]+`)

	// Track unique URLs to count
	seenURLs := make(map[string]bool)

	// Process Substack CDN URLs
	result = substackCDNPattern.ReplaceAllStringFunc(result, func(match string) string {
		if !seenURLs[match] {
			seenURLs[match] = true
			urlsFound++
		}

		localPath := lip.matchURLToLocalImage(match, localImages)
		if localPath != "" {
			if !seenURLs[match+"_localized"] {
				seenURLs[match+"_localized"] = true
				urlsLocalized++
			}
			return localPath
		}
		return match
	})

	// Process direct S3 URLs
	result = substackS3Pattern.ReplaceAllStringFunc(result, func(match string) string {
		if !seenURLs[match] {
			seenURLs[match] = true
			urlsFound++
		}

		localPath := lip.matchURLToLocalImage(match, localImages)
		if localPath != "" {
			if !seenURLs[match+"_localized"] {
				seenURLs[match+"_localized"] = true
				urlsLocalized++
			}
			return localPath
		}
		return match
	})

	return urlsFound, urlsLocalized, result
}

// matchURLToLocalImage attempts to match a remote URL to a local image
func (lip *LocalizeImagesProcessor) matchURLToLocalImage(remoteURL string, localImages map[string]string) string {
	// Extract the original image filename from the URL
	filename := extractFilenameFromRemoteURL(remoteURL)
	if filename == "" {
		return ""
	}

	// Try to match against local images
	if localPath, ok := localImages[filename]; ok {
		return localPath
	}

	return ""
}

// extractFilenameFromRemoteURL extracts the original image filename from a Substack URL
func extractFilenameFromRemoteURL(remoteURL string) string {
	// For Substack CDN URLs, the original URL is encoded after the fetch parameters
	// Example: https://substackcdn.com/image/fetch/w_424,.../https%3A%2F%2Fsubstack-post-media.s3.amazonaws.com%2Fpublic%2Fimages%2Ffilename.png

	// Try to find encoded URL
	if strings.Contains(remoteURL, "substackcdn.com/image/fetch/") {
		// Find the encoded original URL (starts with https%3A)
		idx := strings.Index(remoteURL, "https%3A")
		if idx != -1 {
			encodedURL := remoteURL[idx:]
			decodedURL, err := url.QueryUnescape(encodedURL)
			if err == nil {
				return extractFilenameFromPath(decodedURL)
			}
		}
	}

	// For direct S3 URLs
	if strings.Contains(remoteURL, "substack-post-media.s3.amazonaws.com") {
		return extractFilenameFromPath(remoteURL)
	}

	return extractFilenameFromPath(remoteURL)
}

// extractFilenameFromPath extracts the filename from a URL path
func extractFilenameFromPath(urlStr string) string {
	// Parse the URL
	u, err := url.Parse(urlStr)
	if err != nil {
		// If parsing fails, try to extract filename directly
		parts := strings.Split(urlStr, "/")
		if len(parts) > 0 {
			return parts[len(parts)-1]
		}
		return ""
	}

	// Get the filename from the path
	filename := filepath.Base(u.Path)
	if filename == "" || filename == "." || filename == "/" {
		return ""
	}

	return filename
}

// LocalizeImagesInDocument processes a goquery document to localize image references
// This is useful for testing and can be used by other parts of the codebase
func LocalizeImagesInDocument(doc *goquery.Document, localImages map[string]string) (urlsFound, urlsLocalized int) {
	lip := &LocalizeImagesProcessor{}

	// Process img elements
	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		// Process src attribute
		if src, exists := s.Attr("src"); exists {
			if isRemoteImageURL(src) {
				urlsFound++
				if localPath := lip.matchURLToLocalImage(src, localImages); localPath != "" {
					s.SetAttr("src", localPath)
					urlsLocalized++
				}
			}
		}

		// Process srcset attribute
		if srcset, exists := s.Attr("srcset"); exists {
			newSrcset, found, localized := localizeSourceSet(srcset, localImages, lip)
			urlsFound += found
			urlsLocalized += localized
			if newSrcset != srcset {
				s.SetAttr("srcset", newSrcset)
			}
		}
	})

	// Process source elements (for picture tags)
	doc.Find("source").Each(func(i int, s *goquery.Selection) {
		if srcset, exists := s.Attr("srcset"); exists {
			newSrcset, found, localized := localizeSourceSet(srcset, localImages, lip)
			urlsFound += found
			urlsLocalized += localized
			if newSrcset != srcset {
				s.SetAttr("srcset", newSrcset)
			}
		}
	})

	return urlsFound, urlsLocalized
}

// localizeSourceSet processes a srcset attribute value
func localizeSourceSet(srcset string, localImages map[string]string, lip *LocalizeImagesProcessor) (string, int, int) {
	var urlsFound, urlsLocalized int
	var newParts []string

	// srcset format: "url1 size1, url2 size2, ..."
	parts := strings.Split(srcset, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Split into URL and size descriptor
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}

		srcURL := fields[0]
		descriptor := ""
		if len(fields) > 1 {
			descriptor = " " + strings.Join(fields[1:], " ")
		}

		if isRemoteImageURL(srcURL) {
			urlsFound++
			if localPath := lip.matchURLToLocalImage(srcURL, localImages); localPath != "" {
				newParts = append(newParts, localPath+descriptor)
				urlsLocalized++
				continue
			}
		}
		newParts = append(newParts, part)
	}

	return strings.Join(newParts, ", "), urlsFound, urlsLocalized
}

// isRemoteImageURL checks if a URL is a remote image URL
func isRemoteImageURL(urlStr string) bool {
	return strings.HasPrefix(urlStr, "http://") || strings.HasPrefix(urlStr, "https://")
}
