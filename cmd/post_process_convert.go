package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alexferrari88/sbstck-dl/lib"
	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

// convertCmd represents the convert sub-command
var (
	convertFormat    string
	convertOutputDir string
	convertWithTitle bool
	convertCmd       = &cobra.Command{
		Use:   "convert",
		Short: "Convert HTML files to other formats (markdown, text, HTML)",
		Long: `Convert HTML files in a folder to other formats using existing conversion functionality.

This command reads HTML files from the specified folder and converts them to the target format:
- markdown (md) - Convert HTML to Markdown format
- text (txt) - Convert HTML to plain text format
- html - Convert HTML with title formatting

The converted files will be saved with the new format extension.`,
		Run: func(cmd *cobra.Command, args []string) {
			startTime := time.Now()

			// Validate required flags
			if processUrl == "" {
				log.Fatal("url flag is required")
			}
			if processFolder == "" {
				log.Fatal("folder flag is required")
			}

			// Validate format
			validFormats := map[string]bool{"html": true, "md": true, "txt": true}
			if !validFormats[convertFormat] {
				log.Fatalf("Invalid format: %s. Valid formats are: html, md, txt", convertFormat)
			}

			// Use current folder as output directory if not specified
			outputDir := convertOutputDir
			if outputDir == "" {
				outputDir = processFolder
			}

			// Validate output directory
			if err := validateOutputDirectory(outputDir); err != nil {
				log.Fatalf("Output directory error: %v", err)
			}

			if verbose {
				fmt.Printf("Converting files for Substack URL: %s\n", processUrl)
				fmt.Printf("Source folder: %s\n", processFolder)
				fmt.Printf("Output directory: %s\n", outputDir)
				fmt.Printf("Target format: %s\n", convertFormat)
				if processFile != "" {
					fmt.Printf("Specific file: %s\n", processFile)
				}
			}

			if processDryRun {
				fmt.Println("Dry run mode - showing what would be converted...")
				performDryRun()
				return
			}

			// Process the files
			result, err := processConversion(outputDir)
			if err != nil {
				log.Fatalf("Error during conversion: %v", err)
			}

			// Output results
			if !verbose {
				fmt.Printf("Converted %d files\n", result.ProcessedFiles)
			} else {
				fmt.Printf("\nProcessed %d files out of %d in %s\n", result.ProcessedFiles, result.TotalFiles, time.Since(startTime))
				if len(result.ConvertedFiles) > 0 {
					fmt.Println("Converted files:")
					for _, file := range result.ConvertedFiles {
						fmt.Printf("  - %s\n", file)
					}
				}
				if len(result.FailedFiles) > 0 {
					fmt.Printf("Failed to convert %d files:\n", len(result.FailedFiles))
					for _, file := range result.FailedFiles {
						fmt.Printf("  - %s\n", file)
					}
				}
			}
		},
	}
)

// ConversionResult holds the results of the conversion process
type ConversionResult struct {
	TotalFiles     int
	ProcessedFiles int
	ConvertedFiles []string
	FailedFiles    []string
}

// validateOutputDirectory checks if the output directory exists and is writable
func validateOutputDirectory(outputDir string) error {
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

// performDryRun shows what files would be converted without actually converting them
func performDryRun() {
	filesToProcess, err := findHTMLFilesToConvert()
	if err != nil {
		log.Fatalf("Error finding files: %v", err)
	}

	if len(filesToProcess) == 0 {
		fmt.Println("No HTML files found to convert")
		return
	}

	fmt.Printf("Would convert %d files to %s format:\n", len(filesToProcess), convertFormat)
	for _, file := range filesToProcess {
		outputPath := generateOutputPath(file, convertOutputDir)
		fmt.Printf("  %s -> %s\n", file, outputPath)
	}
	fmt.Println("Dry run complete.")
}

// findHTMLFilesToConvert finds HTML files to process based on the folder and optional file parameter
func findHTMLFilesToConvert() ([]string, error) {
	if processFile != "" {
		// Process specific file
		if !strings.HasSuffix(processFile, ".html") && !strings.HasSuffix(processFile, ".HTML") {
			return nil, fmt.Errorf("file must be an HTML file: %s", processFile)
		}

		filePath := filepath.Join(processFolder, processFile)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return nil, fmt.Errorf("file does not exist: %s", filePath)
		}
		return []string{filePath}, nil
	}

	// Find all HTML files in folder
	var htmlFiles []string

	// Check for .html files
	pattern := filepath.Join(processFolder, "*.html")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}
	htmlFiles = append(htmlFiles, files...)

	// Check for .HTML files (case insensitive)
	patternUpper := filepath.Join(processFolder, "*.HTML")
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
			convertedPath := generateOutputPath(file, convertOutputDir)
			if _, err := os.Stat(convertedPath); os.IsNotExist(err) {
				filteredFiles = append(filteredFiles, file)
			}
		}
	}

	// Apply count limit if specified
	if count > 0 && len(filteredFiles) > count {
		filteredFiles = filteredFiles[:count]
	}

	return filteredFiles, nil
}

// generateOutputPath creates the output file path for a converted file
func generateOutputPath(inputFile, outputDir string) string {
	if outputDir == "" {
		outputDir = filepath.Dir(inputFile)
	}

	basename := filepath.Base(inputFile)
	nameWithoutExt := strings.TrimSuffix(basename, filepath.Ext(basename))
	convertedName := fmt.Sprintf("%s.%s", nameWithoutExt, convertFormat)

	return filepath.Join(outputDir, convertedName)
}

// processConversion performs the actual conversion of files
func processConversion(outputDir string) (*ConversionResult, error) {
	filesToProcess, err := findHTMLFilesToConvert()
	if err != nil {
		return nil, fmt.Errorf("error finding files to process: %w", err)
	}

	result := &ConversionResult{
		TotalFiles:     len(filesToProcess),
		ProcessedFiles: 0,
		ConvertedFiles: make([]string, 0),
		FailedFiles:    make([]string, 0),
	}

	if len(filesToProcess) == 0 {
		return result, nil
	}

	// Create progress bar for batch conversions
	var bar *progressbar.ProgressBar
	if result.TotalFiles > 1 {
		bar = progressbar.NewOptions(result.TotalFiles,
			progressbar.OptionSetWidth(25),
			progressbar.OptionSetDescription("converting"),
			progressbar.OptionShowCount())
	}

	// Create offline processor to convert HTML files to Post objects
	processor, err := lib.NewOfflineProcessor(processFolder, processUrl, fetcher)
	if err != nil {
		return nil, fmt.Errorf("failed to create processor: %w", err)
	}

	// Process each file
	for _, htmlFile := range filesToProcess {
		if verbose {
			fmt.Printf("Converting: %s\n", htmlFile)
		}

		// Convert HTML file to Post object
		post, err := processor.ConvertHTMLFileToPost(htmlFile)
		if err != nil {
			if verbose {
				fmt.Printf("Failed to parse HTML file %s: %v\n", htmlFile, err)
			}
			result.FailedFiles = append(result.FailedFiles, htmlFile)
			if bar != nil {
				bar.Add(1)
			}
			continue
		}

		// Generate output path
		outputPath := generateOutputPath(htmlFile, outputDir)

		// Convert and write to file
		if err := post.WriteToFile(outputPath, convertFormat); err != nil {
			if verbose {
				fmt.Printf("Failed to write converted file %s: %v\n", outputPath, err)
			}
			result.FailedFiles = append(result.FailedFiles, htmlFile)
		} else {
			result.ConvertedFiles = append(result.ConvertedFiles, outputPath)
			result.ProcessedFiles++
			if verbose {
				fmt.Printf("Converted to: %s\n", outputPath)
			}
		}

		if bar != nil {
			bar.Add(1)
		}
	}

	return result, nil
}

func init() {
	// Add convert-specific flags
	convertCmd.Flags().StringVar(&convertFormat, "format", "md", "Target format for conversion (html, md, txt)")
	convertCmd.Flags().StringVar(&convertOutputDir, "output-dir", "", "Output directory for converted files (default: same as input folder)")
	convertCmd.Flags().BoolVar(&convertWithTitle, "with-title", true, "Include title in converted content")
}
