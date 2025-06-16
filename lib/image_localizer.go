package lib

import (
	"context"
	"crypto/md5"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/schollz/progressbar/v3"
)

// ImageLocalizer handles the process of downloading images and modifying HTML
// to reference local image files for offline reading.
type ImageLocalizer struct {
	fetcher *Fetcher
}

// LocalizationResult contains the results of the image localization process.
type LocalizationResult struct {
	PostDirectory     string
	ImagesDownloaded  int
	ImagesFailed      int
	OriginalHTMLPath  string
	ModifiedHTMLPath  string
	ImagesDirectory   string
}

// ImageMapping represents the mapping from original URL to local path.
type ImageMapping struct {
	OriginalURL string
	LocalPath   string
	FileName    string
	Downloaded  bool
	Error       error
}

// NewImageLocalizer creates a new ImageLocalizer with the provided Fetcher.
func NewImageLocalizer(fetcher *Fetcher) *ImageLocalizer {
	return &ImageLocalizer{
		fetcher: fetcher,
	}
}

// LocalizeImages processes a post to download all images and create an offline-readable version.
func (il *ImageLocalizer) LocalizeImages(ctx context.Context, post Post, outputDir string) (*LocalizationResult, error) {
	// Create post directory using sanitized post name
	postDir := il.createPostDirectory(post, outputDir)

	// Create images subdirectory
	imagesDir := filepath.Join(postDir, "images")
	if err := os.MkdirAll(imagesDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create images directory: %w", err)
	}

	// Save original HTML
	originalHTMLPath := filepath.Join(postDir, "original.html")
	if err := il.saveOriginalHTML(post, originalHTMLPath); err != nil {
		return nil, fmt.Errorf("failed to save original HTML: %w", err)
	}

	// Parse HTML and discover images
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(post.BodyHTML))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Find all image URLs
	imageURLs := il.extractImageURLs(doc)

	if len(imageURLs) == 0 {
		// No images found, just save the original HTML as index.html
		modifiedHTMLPath := filepath.Join(postDir, "index.html")
		if err := il.saveModifiedHTML(post, modifiedHTMLPath, nil); err != nil {
			return nil, fmt.Errorf("failed to save modified HTML: %w", err)
		}

		return &LocalizationResult{
			PostDirectory:     postDir,
			ImagesDownloaded:  0,
			ImagesFailed:      0,
			OriginalHTMLPath:  originalHTMLPath,
			ModifiedHTMLPath:  modifiedHTMLPath,
			ImagesDirectory:   imagesDir,
		}, nil
	}

	// Create image mappings
	imageMappings := il.createImageMappings(imageURLs, imagesDir)

	// Download images with progress bar
	bar := progressbar.NewOptions(len(imageMappings),
		progressbar.OptionSetWidth(25),
		progressbar.OptionSetDescription("downloading images"),
		progressbar.OptionShowCount())

	downloaded, failed := il.downloadImages(ctx, imageMappings, bar)

	// Modify HTML with local image references
	modifiedHTMLPath := filepath.Join(postDir, "index.html")
	if err := il.saveModifiedHTML(post, modifiedHTMLPath, imageMappings); err != nil {
		return nil, fmt.Errorf("failed to save modified HTML: %w", err)
	}

	return &LocalizationResult{
		PostDirectory:     postDir,
		ImagesDownloaded:  downloaded,
		ImagesFailed:      failed,
		OriginalHTMLPath:  originalHTMLPath,
		ModifiedHTMLPath:  modifiedHTMLPath,
		ImagesDirectory:   imagesDir,
	}, nil
}

// createPostDirectory creates a directory for the post using sanitized title/slug.
func (il *ImageLocalizer) createPostDirectory(post Post, outputDir string) string {
	// Create a safe directory name using title or slug
	dirName := post.Title
	if dirName == "" {
		dirName = post.Slug
	}

	// Sanitize the directory name
	dirName = il.sanitizeFilename(dirName)

	postDir := filepath.Join(outputDir, dirName)

	// Handle directory collisions by adding a counter
	originalDir := postDir
	counter := 1
	for {
		if _, err := os.Stat(postDir); os.IsNotExist(err) {
			break
		}
		postDir = fmt.Sprintf("%s_%d", originalDir, counter)
		counter++
	}

	// Create the directory
	if err := os.MkdirAll(postDir, 0755); err != nil {
		// If we can't create the directory, fall back to output dir
		return outputDir
	}

	return postDir
}

// sanitizeFilename removes or replaces characters that are not safe for filenames.
func (il *ImageLocalizer) sanitizeFilename(filename string) string {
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

// saveOriginalHTML saves the original HTML content to a file.
func (il *ImageLocalizer) saveOriginalHTML(post Post, path string) error {
	htmlContent := post.ToHTML(true) // Include title
	return os.WriteFile(path, []byte(htmlContent), 0644)
}

// extractImageURLs finds all image URLs in the HTML document.
func (il *ImageLocalizer) extractImageURLs(doc *goquery.Document) []string {
	var urls []string
	seen := make(map[string]bool)

	// Find img tags
	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		if src, exists := s.Attr("src"); exists && src != "" {
			if !seen[src] {
				urls = append(urls, src)
				seen[src] = true
			}
		}
	})

	// Find CSS background images (basic implementation)
	doc.Find("*").Each(func(i int, s *goquery.Selection) {
		if style, exists := s.Attr("style"); exists {
			if matches := regexp.MustCompile(`background-image:\s*url\(['"]?([^'"]+)['"]?\)`).FindStringSubmatch(style); len(matches) > 1 {
				url := matches[1]
				if !seen[url] {
					urls = append(urls, url)
					seen[url] = true
				}
			}
		}
	})

	return urls
}

// createImageMappings creates mappings from original URLs to local file paths.
func (il *ImageLocalizer) createImageMappings(urls []string, imagesDir string) []*ImageMapping {
	mappings := make([]*ImageMapping, len(urls))

	for i, url := range urls {
		filename := il.generateUniqueFilename(url)
		localPath := filepath.Join(imagesDir, filename)

		mappings[i] = &ImageMapping{
			OriginalURL: url,
			LocalPath:   localPath,
			FileName:    filename,
			Downloaded:  false,
		}
	}

	return mappings
}

// generateUniqueFilename generates a unique filename for an image URL.
func (il *ImageLocalizer) generateUniqueFilename(imageURL string) string {
	// Parse URL to get the original filename
	u, err := url.Parse(imageURL)
	if err != nil {
		return il.hashFilename(imageURL)
	}

	// Extract filename from path
	filename := filepath.Base(u.Path)

	// If no extension or filename, generate from hash
	if filename == "" || filename == "." || !strings.Contains(filename, ".") {
		return il.hashFilename(imageURL)
	}

	// Ensure the filename is safe
	filename = il.sanitizeFilename(filename)

	// Add hash prefix to avoid collisions
	hash := fmt.Sprintf("%x", md5.Sum([]byte(imageURL)))[:8]
	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)

	return fmt.Sprintf("%s_%s%s", hash, name, ext)
}

// hashFilename creates a filename based on the URL hash.
func (il *ImageLocalizer) hashFilename(imageURL string) string {
	hash := fmt.Sprintf("%x", md5.Sum([]byte(imageURL)))
	return fmt.Sprintf("%s.jpg", hash[:16]) // Default to .jpg
}

// downloadImages downloads all images concurrently and updates the mappings.
func (il *ImageLocalizer) downloadImages(ctx context.Context, mappings []*ImageMapping, bar *progressbar.ProgressBar) (downloaded, failed int) {
	// Extract URLs for batch download
	urls := make([]string, len(mappings))
	urlToMapping := make(map[string]*ImageMapping)

	for i, mapping := range mappings {
		urls[i] = mapping.OriginalURL
		urlToMapping[mapping.OriginalURL] = mapping
	}

	// Download images using the fetcher
	for result := range il.fetcher.FetchURLs(ctx, urls) {
		mapping := urlToMapping[result.Url]
		bar.Add(1)

		if result.Error != nil {
			mapping.Error = result.Error
			failed++
			continue
		}

		// Save the image
		if err := il.saveImage(result.Body, mapping.LocalPath); err != nil {
			mapping.Error = err
			failed++
		} else {
			mapping.Downloaded = true
			downloaded++
		}

		result.Body.Close()
	}

	return downloaded, failed
}

// saveImage saves an image from a ReadCloser to a file.
func (il *ImageLocalizer) saveImage(body io.ReadCloser, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, body)
	return err
}

// saveModifiedHTML saves the HTML with modified image references.
func (il *ImageLocalizer) saveModifiedHTML(post Post, path string, mappings []*ImageMapping) error {
	htmlContent := post.ToHTML(true) // Include title

	if mappings != nil {
		// Replace image URLs with local paths
		for _, mapping := range mappings {
			if mapping.Downloaded {
				// Replace with relative path
				relativePath := filepath.Join("images", mapping.FileName)
				htmlContent = strings.ReplaceAll(htmlContent, mapping.OriginalURL, relativePath)
			}
		}
	}

	return os.WriteFile(path, []byte(htmlContent), 0644)
}