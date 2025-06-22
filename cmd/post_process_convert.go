package cmd

import (
	"fmt"
	"log"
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
			if err := lib.ValidateOutputDirectory(outputDir); err != nil {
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

			// Create convert processor
			processor, err := lib.NewConvertProcessor(processFolder, processUrl, fetcher)
			if err != nil {
				log.Fatalf("Failed to create convert processor: %v", err)
			}

			// Set up processing options
			options := lib.ConvertOptions{
				SpecificFile: processFile,
				Count:        count,
				Format:       convertFormat,
				OutputDir:    outputDir,
				WithTitle:    convertWithTitle,
			}

			if processDryRun {
				fmt.Println("Dry run mode - showing what would be converted...")
				performDryRun(processor, options)
				return
			}

			// Process the files
			result, err := processor.ProcessFiles(options)
			if err != nil {
				log.Fatalf("Error during conversion: %v", err)
			}

			// Show progress bar if we have files to process
			if result.TotalFiles > 1 {
				bar := progressbar.NewOptions(result.TotalFiles,
					progressbar.OptionSetWidth(25),
					progressbar.OptionSetDescription("converting"),
					progressbar.OptionShowCount())

				// Since processing is already done, complete the bar
				for i := 0; i < result.ProcessedFiles; i++ {
					bar.Add(1)
				}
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

// performDryRun shows what files would be converted without actually converting them
func performDryRun(processor *lib.ConvertProcessor, options lib.ConvertOptions) {
	filesToProcess, err := processor.GetFilesToProcess(options)
	if err != nil {
		log.Fatalf("Error finding files: %v", err)
	}

	if len(filesToProcess) == 0 {
		fmt.Println("No HTML files found to convert")
		return
	}

	fmt.Printf("Would convert %d files to %s format:\n", len(filesToProcess), options.Format)
	for _, file := range filesToProcess {
		// We need to create a temporary processor to generate output paths for display
		// This is a bit of a hack but keeps the dry run functionality working
		outputPath := generateOutputPathForDisplay(file, options.OutputDir, options.Format)
		fmt.Printf("  %s -> %s\n", file, outputPath)
	}
	fmt.Println("Dry run complete.")
}

// generateOutputPathForDisplay is a helper function for dry run display
func generateOutputPathForDisplay(inputFile, outputDir, format string) string {
	if outputDir == "" {
		outputDir = processFolder
	}

	basename := inputFile[len(processFolder):]
	if basename[0] == '/' {
		basename = basename[1:]
	}

	nameWithoutExt := basename[:len(basename)-5] // Remove .html
	convertedName := fmt.Sprintf("%s.%s", nameWithoutExt, format)

	return fmt.Sprintf("%s/%s", outputDir, convertedName)
}

func init() {
	// Add convert-specific flags
	convertCmd.Flags().StringVar(&convertFormat, "format", "md", "Target format for conversion (html, md, txt)")
	convertCmd.Flags().StringVar(&convertOutputDir, "output-dir", "", "Output directory for converted files (default: same as input folder)")
	convertCmd.Flags().BoolVar(&convertWithTitle, "with-title", true, "Include title in converted content")
}
