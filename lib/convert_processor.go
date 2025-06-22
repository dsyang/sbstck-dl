package lib

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ConvertProcessor handles the conversion of HTML files to other formats
type ConvertProcessor struct {
	folder           string
	baseURL          string
	offlineProcessor *OfflineProcessor
}

// NewConvertProcessor creates a new ConvertProcessor instance
func NewConvertProcessor(folder, baseURL string, fetcher *Fetcher) (*ConvertProcessor, error) {
	if _, err := os.Stat(folder); os.IsNotExist(err) {
		return nil, fmt.Errorf("folder does not exist: %s", folder)
	}

	// Create an OfflineProcessor to handle HTML to Post conversion
	offlineProcessor, err := NewOfflineProcessor(folder, baseURL, fetcher)
	if err != nil {
		return nil, fmt.Errorf("failed to create offline processor: %w", err)
	}

	return &ConvertProcessor{
		folder:           folder,
		baseURL:          baseURL,
		offlineProcessor: offlineProcessor,
	}, nil
}

// ConvertOptions contains options for conversion processing
type ConvertOptions struct {
	SpecificFile string
	Count        int
	Format       string
	OutputDir    string
}

// ConvertResult contains the results of the conversion process
type ConvertResult struct {
	TotalFiles     int
	ProcessedFiles int
	ConvertedFiles []string
	FailedFiles    []string
}

// ProcessFiles processes HTML files and converts them to the target format
func (cp *ConvertProcessor) ProcessFiles(options ConvertOptions) (*ConvertResult, error) {
	filesToProcess, err := cp.findHTMLFilesToConvert(options.SpecificFile, options.Format, options.OutputDir)
	if err != nil {
		return nil, fmt.Errorf("error finding files to process: %w", err)
	}

	result := &ConvertResult{
		TotalFiles:     len(filesToProcess),
		ProcessedFiles: 0,
		ConvertedFiles: make([]string, 0),
		FailedFiles:    make([]string, 0),
	}

	if len(filesToProcess) == 0 {
		return result, nil
	}

	// Apply count limit if specified
	if options.Count > 0 && len(filesToProcess) > options.Count {
		filesToProcess = filesToProcess[:options.Count]
		result.TotalFiles = len(filesToProcess)
	}

	// Process each file
	for _, htmlFile := range filesToProcess {
		// Convert HTML file to Post object
		post, err := cp.offlineProcessor.ConvertHTMLFileToPost(htmlFile)
		if err != nil {
			result.FailedFiles = append(result.FailedFiles, htmlFile)
			continue
		}

		// Generate output path
		outputPath := cp.generateOutputPath(htmlFile, options.OutputDir, options.Format)

		// Convert and write to file (without adding title since HTML already contains it)
		if err := post.WriteToFileWithTitle(outputPath, options.Format, false); err != nil {
			result.FailedFiles = append(result.FailedFiles, htmlFile)
		} else {
			result.ConvertedFiles = append(result.ConvertedFiles, outputPath)
			result.ProcessedFiles++
		}
	}

	return result, nil
}

// findHTMLFilesToConvert finds HTML files to process based on the folder and optional file parameter
func (cp *ConvertProcessor) findHTMLFilesToConvert(specificFile, format, outputDir string) ([]string, error) {
	if specificFile != "" {
		// Process specific file
		if !strings.HasSuffix(specificFile, ".html") && !strings.HasSuffix(specificFile, ".HTML") {
			return nil, fmt.Errorf("file must be an HTML file: %s", specificFile)
		}

		filePath := filepath.Join(cp.folder, specificFile)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return nil, fmt.Errorf("file does not exist: %s", filePath)
		}
		return []string{filePath}, nil
	}

	// Find all HTML files in folder
	var htmlFiles []string

	// Check for .html files
	pattern := filepath.Join(cp.folder, "*.html")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	htmlFiles = append(htmlFiles, files...)

	// Check for .HTML files (case insensitive)
	patternUpper := filepath.Join(cp.folder, "*.HTML")
	filesUpper, err := filepath.Glob(patternUpper)
	if err == nil {
		htmlFiles = append(htmlFiles, filesUpper...)
	}

	// Filter out files that are already converted or are in processed directories
	var filteredFiles []string
	for _, file := range htmlFiles {
		basename := filepath.Base(file)
		// Skip files that are index/original files
		if basename != "index.html" && basename != "original.html" {
			// Check if this file has already been converted
			convertedPath := cp.generateOutputPath(file, outputDir, format)
			if _, err := os.Stat(convertedPath); os.IsNotExist(err) {
				filteredFiles = append(filteredFiles, file)
			}
		}
	}

	return filteredFiles, nil
}

// generateOutputPath creates the output file path for a converted file
func (cp *ConvertProcessor) generateOutputPath(inputFile, outputDir, format string) string {
	if outputDir == "" {
		outputDir = filepath.Dir(inputFile)
	}

	basename := filepath.Base(inputFile)
	nameWithoutExt := strings.TrimSuffix(basename, filepath.Ext(basename))
	convertedName := fmt.Sprintf("%s.%s", nameWithoutExt, format)

	return filepath.Join(outputDir, convertedName)
}

// ValidateOutputDirectory checks if the output directory exists and is writable
func ValidateOutputDirectory(outputDir string) error {
	// Create directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Check if directory is writable by creating a temporary file
	tempFile := filepath.Join(outputDir, ".write_test_tmp")
	file, err := os.Create(tempFile)
	if err != nil {
		return fmt.Errorf("output directory is not writable: %w", err)
	}
	file.Close()
	os.Remove(tempFile)

	return nil
}

// GetFilesToProcess returns the list of files that would be processed (useful for dry runs)
func (cp *ConvertProcessor) GetFilesToProcess(options ConvertOptions) ([]string, error) {
	return cp.findHTMLFilesToConvert(options.SpecificFile, options.Format, options.OutputDir)
}
