package lib

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// OfflineProcessor handles the processing of HTML files for offline reading
type OfflineProcessor struct {
	folder          string
	baseURL         string
	imageDownloader *ImageDownloader
}

// NewOfflineProcessor creates a new OfflineProcessor instance
func NewOfflineProcessor(folder, baseURL string, fetcher *Fetcher) (*OfflineProcessor, error) {
	if _, err := os.Stat(folder); os.IsNotExist(err) {
		return nil, fmt.Errorf("folder does not exist: %s", folder)
	}

	return &OfflineProcessor{
		folder:          folder,
		baseURL:         baseURL,
		imageDownloader: NewImageDownloader(fetcher),
	}, nil
}

// OfflineProcessingOptions contains options for offline processing
type OfflineProcessingOptions struct {
	SpecificFile string
	Count        int
	OutputDir    string
}

// OfflineProcessingResult contains the results of offline processing
type OfflineProcessingResult struct {
	TotalFiles            int
	ProcessedFiles        int
	TotalImagesDownloaded int
	TotalImagesFailed     int
	ProcessedPosts        []string // directories created
}

// ProcessFiles processes HTML files for offline reading
func (op *OfflineProcessor) ProcessFiles(ctx context.Context, options OfflineProcessingOptions) (*OfflineProcessingResult, error) {
	filesToProcess, err := op.findHTMLFilesToProcess(options.SpecificFile)
	if err != nil {
		return nil, fmt.Errorf("error finding files to process: %w", err)
	}

	if len(filesToProcess) == 0 {
		return &OfflineProcessingResult{
			TotalFiles: 0,
		}, nil
	}

	// Filter out existing posts
	filesToProcess, err = FilterExistingHTMLFiles(filesToProcess, op.folder, op.baseURL)
	if err != nil {
		// Continue processing even if filtering fails
		// The error will be logged by the caller
	}

	// Apply count limit if specified
	if options.Count > 0 && len(filesToProcess) > options.Count {
		filesToProcess = filesToProcess[:options.Count]
	}

	result := &OfflineProcessingResult{
		TotalFiles:            len(filesToProcess),
		ProcessedFiles:        0,
		TotalImagesDownloaded: 0,
		TotalImagesFailed:     0,
		ProcessedPosts:        make([]string, 0),
	}

	// Determine output directory - use options.OutputDir if specified, otherwise use input folder
	outputDir := options.OutputDir
	if outputDir == "" {
		outputDir = op.folder
	}

	// Process each file
	for _, htmlFile := range filesToProcess {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}

		post, err := op.convertHTMLFileToPost(htmlFile)
		if err != nil {
			// Skip this file but continue processing others
			continue
		}

		downloadResult, err := op.imageDownloader.DownloadImages(ctx, post, outputDir)
		if err != nil {
			// Skip this file but continue processing others
			continue
		}

		result.ProcessedFiles++
		result.TotalImagesDownloaded += downloadResult.ImagesDownloaded
		result.TotalImagesFailed += downloadResult.ImagesFailed
		result.ProcessedPosts = append(result.ProcessedPosts, downloadResult.PostDirectory)
	}

	return result, nil
}

// ConvertHTMLFileToPost converts an HTML file to a Post object
func (op *OfflineProcessor) ConvertHTMLFileToPost(htmlFilePath string) (Post, error) {
	return op.convertHTMLFileToPost(htmlFilePath)
}

// FindHTMLFilesToProcess finds HTML files to process based on the folder and optional file parameter
func (op *OfflineProcessor) FindHTMLFilesToProcess(specificFile string) ([]string, error) {
	return op.findHTMLFilesToProcess(specificFile)
}

// findHTMLFilesToProcess finds HTML files to process based on the folder and optional file parameter
func (op *OfflineProcessor) findHTMLFilesToProcess(specificFile string) ([]string, error) {
	if specificFile != "" {
		// Process specific file
		if !strings.HasSuffix(specificFile, ".html") && !strings.HasSuffix(specificFile, ".HTML") {
			return nil, fmt.Errorf("file must be an HTML file: %s", specificFile)
		}

		filePath := filepath.Join(op.folder, specificFile)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return nil, fmt.Errorf("file does not exist: %s", filePath)
		}
		return []string{filePath}, nil
	}

	// Find all HTML files in folder
	pattern := filepath.Join(op.folder, "*.html")
	htmlFiles, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}

	// Also check for .HTML extension (case insensitive)
	patternUpper := filepath.Join(op.folder, "*.HTML")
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
func (op *OfflineProcessor) convertHTMLFileToPost(htmlFilePath string) (Post, error) {
	// Read the HTML file
	content, err := os.ReadFile(htmlFilePath)
	if err != nil {
		return Post{}, fmt.Errorf("failed to read HTML file: %w", err)
	}

	// Parse HTML to extract title and body
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(content)))
	if err != nil {
		return Post{}, fmt.Errorf("failed to parse HTML: %w", err)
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
	slug := ExtractSlugFromFilename(filename)

	// Extract date from filename if present
	postDate := ExtractDateFromFilename(filename)

	// Construct canonical URL
	canonicalURL := ""
	if op.baseURL != "" && slug != "" {
		canonicalURL = fmt.Sprintf("%s/p/%s", strings.TrimSuffix(op.baseURL, "/"), slug)
	}

	return Post{
		Title:        title,
		Slug:         slug,
		BodyHTML:     bodyHTML,
		PostDate:     postDate,
		CanonicalUrl: canonicalURL,
		Type:         "newsletter",
	}, nil
}
