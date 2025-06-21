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

// ImageDownloader handles the process of downloading images and modifying HTML
// to reference local image files for offline reading.
type ImageDownloader struct {
	fetcher *Fetcher
}

// DownloadResult contains the results of the image download process.
type DownloadResult struct {
	PostDirectory    string
	ImagesDownloaded int
	ImagesFailed     int
	OriginalHTMLPath string
	ModifiedHTMLPath string
	ImagesDirectory  string
}

// ImageMapping represents the mapping from original URL to local path.
type ImageMapping struct {
	OriginalURL string
	LocalPath   string
	FileName    string
	Downloaded  bool
	Error       error
}

// NewImageDownloader creates a new ImageDownloader with the provided Fetcher.
func NewImageDownloader(fetcher *Fetcher) *ImageDownloader {
	return &ImageDownloader{
		fetcher: fetcher,
	}
}

// DownloadImages processes a post to download all images and create an offline-readable version.
func (id *ImageDownloader) DownloadImages(ctx context.Context, post Post, outputDir string, skipOriginalHTML bool) (*DownloadResult, error) {
	// Create post directory using sanitized post name
	postDir := id.createPostDirectory(post, outputDir)

	// Create images subdirectory
	imagesDir := filepath.Join(postDir, "images")
	if err := os.MkdirAll(imagesDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create images directory: %w", err)
	}

	// Save original HTML only if not skipped
	originalHTMLPath := ""
	if !skipOriginalHTML {
		originalHTMLPath = filepath.Join(postDir, "original.html")
		if err := id.saveOriginalHTML(post, originalHTMLPath); err != nil {
			return nil, fmt.Errorf("failed to save original HTML: %w", err)
		}
	}

	// Parse HTML and discover images
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(post.BodyHTML))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Find all image URLs
	imageURLs := id.extractImageURLs(doc)

	if len(imageURLs) == 0 {
		// No images found, just save the modified HTML as index.html
		modifiedHTMLPath := filepath.Join(postDir, "index.html")
		if err := id.saveModifiedHTML(post, modifiedHTMLPath, nil); err != nil {
			return nil, fmt.Errorf("failed to save modified HTML: %w", err)
		}

		return &DownloadResult{
			PostDirectory:    postDir,
			ImagesDownloaded: 0,
			ImagesFailed:     0,
			OriginalHTMLPath: originalHTMLPath,
			ModifiedHTMLPath: modifiedHTMLPath,
			ImagesDirectory:  imagesDir,
		}, nil
	}

	// Create image mappings
	imageMappings := id.createImageMappings(imageURLs, imagesDir)

	// Download images with progress bar
	bar := progressbar.NewOptions(len(imageMappings),
		progressbar.OptionSetWidth(25),
		progressbar.OptionSetDescription("downloading images"),
		progressbar.OptionShowCount())

	downloaded, failed := id.downloadImages(ctx, imageMappings, bar)

	// Modify HTML with local image references
	modifiedHTMLPath := filepath.Join(postDir, "index.html")
	if err := id.saveModifiedHTML(post, modifiedHTMLPath, imageMappings); err != nil {
		return nil, fmt.Errorf("failed to save modified HTML: %w", err)
	}

	return &DownloadResult{
		PostDirectory:    postDir,
		ImagesDownloaded: downloaded,
		ImagesFailed:     failed,
		OriginalHTMLPath: originalHTMLPath,
		ModifiedHTMLPath: modifiedHTMLPath,
		ImagesDirectory:  imagesDir,
	}, nil
}

// createPostDirectory creates a directory for the post using date prefix and slug to match download command naming.
func (id *ImageDownloader) createPostDirectory(post Post, outputDir string) string {
	// Use slug to match the download command's naming convention
	dirName := post.Slug
	if dirName == "" {
		// Only fallback to title if slug is empty
		dirName = post.Title
	}

	// Sanitize the directory name
	dirName = id.sanitizeFilename(dirName)

	// Add date prefix to match the download command's behavior
	datePrefix := ConvertDateTime(post.PostDate)
	if datePrefix != "" {
		dirName = fmt.Sprintf("%s_%s", datePrefix, dirName)
	}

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
func (id *ImageDownloader) sanitizeFilename(filename string) string {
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
func (id *ImageDownloader) saveOriginalHTML(post Post, path string) error {
	htmlContent := post.ToHTML(true) // Include title
	return os.WriteFile(path, []byte(htmlContent), 0644)
}

// extractImageURLs finds all image URLs in the HTML document.
func (id *ImageDownloader) extractImageURLs(doc *goquery.Document) []string {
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
func (id *ImageDownloader) createImageMappings(urls []string, imagesDir string) []*ImageMapping {
	mappings := make([]*ImageMapping, len(urls))

	for i, url := range urls {
		filename := id.generateUniqueFilename(url)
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
func (id *ImageDownloader) generateUniqueFilename(imageURL string) string {
	// Parse URL to get the original filename
	u, err := url.Parse(imageURL)
	if err != nil {
		return id.hashFilename(imageURL)
	}

	// Extract filename from path
	filename := filepath.Base(u.Path)

	// If no extension or filename, generate from hash
	if filename == "" || filename == "." || !strings.Contains(filename, ".") {
		return id.hashFilename(imageURL)
	}

	// Ensure the filename is safe
	filename = id.sanitizeFilename(filename)

	// Add hash prefix to avoid collisions
	hash := fmt.Sprintf("%x", md5.Sum([]byte(imageURL)))[:8]
	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)

	return fmt.Sprintf("%s_%s%s", hash, name, ext)
}

// hashFilename creates a filename based on the URL hash.
func (id *ImageDownloader) hashFilename(imageURL string) string {
	hash := fmt.Sprintf("%x", md5.Sum([]byte(imageURL)))
	return fmt.Sprintf("%s.jpg", hash[:16]) // Default to .jpg
}

// downloadImages downloads all images concurrently and updates the mappings.
func (id *ImageDownloader) downloadImages(ctx context.Context, mappings []*ImageMapping, bar *progressbar.ProgressBar) (downloaded, failed int) {
	// Extract URLs for batch download
	urls := make([]string, len(mappings))
	urlToMapping := make(map[string]*ImageMapping)

	for i, mapping := range mappings {
		urls[i] = mapping.OriginalURL
		urlToMapping[mapping.OriginalURL] = mapping
	}

	// Download images using the fetcher
	for result := range id.fetcher.FetchURLs(ctx, urls) {
		mapping := urlToMapping[result.Url]
		bar.Add(1)

		if result.Error != nil {
			mapping.Error = result.Error
			failed++
			continue
		}

		// Save the image
		if err := id.saveImage(result.Body, mapping.LocalPath); err != nil {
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
func (id *ImageDownloader) saveImage(body io.ReadCloser, path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, body)
	return err
}

// saveModifiedHTML saves the HTML with modified image references.
func (id *ImageDownloader) saveModifiedHTML(post Post, path string, mappings []*ImageMapping) error {
	htmlContent := post.ToHTML(true) // Include title

	// Replace image URLs with local paths
	for _, mapping := range mappings {
		if mapping.Downloaded {
			// Replace with relative path
			relativePath := filepath.Join("images", mapping.FileName)
			htmlContent = strings.ReplaceAll(htmlContent, mapping.OriginalURL, relativePath)
		}
	}

	return os.WriteFile(path, []byte(htmlContent), 0644)
}
