package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexferrari88/sbstck-dl/lib"
)

func TestValidateOutputDirectory(t *testing.T) {
	tests := []struct {
		name        string
		setupFunc   func() string
		shouldError bool
	}{
		{
			name: "existing writable directory",
			setupFunc: func() string {
				return t.TempDir()
			},
			shouldError: false,
		},
		{
			name: "non-existent directory (should be created)",
			setupFunc: func() string {
				tempDir := t.TempDir()
				return filepath.Join(tempDir, "new-dir")
			},
			shouldError: false,
		},
		{
			name: "invalid path",
			setupFunc: func() string {
				return "/dev/null/invalid" // This should fail
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outputDir := tt.setupFunc()
			err := validateOutputDirectory(outputDir)

			if tt.shouldError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				// Verify directory exists and is writable
				if _, statErr := os.Stat(outputDir); os.IsNotExist(statErr) {
					t.Errorf("Expected directory to be created, but it doesn't exist")
				}
			}
		})
	}
}

func TestFindHTMLFilesToConvert(t *testing.T) {
	// Create a temporary directory with test files
	tempDir := t.TempDir()

	// Create various test files
	testFiles := []string{
		"20231215_142030_post1.html",
		"20231216_100000_post2.html",
		"index.html",           // Should be filtered out
		"original.html",        // Should be filtered out
		"regular-file.txt",     // Should be filtered out
		"post3.HTML",           // Should be included (uppercase extension)
		"already_converted.md", // Should be ignored
	}

	for _, file := range testFiles {
		filePath := filepath.Join(tempDir, file)
		err := os.WriteFile(filePath, []byte("<html></html>"), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
	}

	// Save original values
	originalProcessFolder := processFolder
	originalProcessFile := processFile
	originalCount := count
	originalConvertFormat := convertFormat
	originalConvertOutputDir := convertOutputDir

	// Set up test values
	processFolder = tempDir
	convertFormat = "md"
	convertOutputDir = ""

	// Restore original values after test
	defer func() {
		processFolder = originalProcessFolder
		processFile = originalProcessFile
		count = originalCount
		convertFormat = originalConvertFormat
		convertOutputDir = originalConvertOutputDir
	}()

	t.Run("find all HTML files", func(t *testing.T) {
		processFile = ""
		count = 0

		files, err := findHTMLFilesToConvert()
		if err != nil {
			t.Fatalf("findHTMLFilesToConvert failed: %v", err)
		}

		// Should find 3 files: post1.html, post2.html, post3.HTML
		expectedCount := 3
		if len(files) != expectedCount {
			t.Errorf("Expected %d files, got %d: %v", expectedCount, len(files), files)
		}

		// Verify filtered files are not included
		for _, file := range files {
			basename := filepath.Base(file)
			if basename == "index.html" || basename == "original.html" {
				t.Errorf("Should not include filtered file: %s", basename)
			}
		}
	})

	t.Run("find specific file", func(t *testing.T) {
		processFile = "20231215_142030_post1.html"
		count = 0

		files, err := findHTMLFilesToConvert()
		if err != nil {
			t.Fatalf("findHTMLFilesToConvert with specific file failed: %v", err)
		}

		if len(files) != 1 {
			t.Errorf("Expected 1 file when specifying specific file, got %d", len(files))
		}

		if len(files) > 0 && filepath.Base(files[0]) != processFile {
			t.Errorf("Expected specific file %s, got %s", processFile, filepath.Base(files[0]))
		}
	})

	t.Run("specific file not found", func(t *testing.T) {
		processFile = "non-existent.html"
		count = 0

		_, err := findHTMLFilesToConvert()
		if err == nil {
			t.Errorf("Expected error for non-existent file")
		}
	})

	t.Run("non-HTML file", func(t *testing.T) {
		processFile = "regular-file.txt"
		count = 0

		_, err := findHTMLFilesToConvert()
		if err == nil {
			t.Errorf("Expected error for non-HTML file")
		}
	})

	t.Run("count limit", func(t *testing.T) {
		processFile = ""
		count = 2

		files, err := findHTMLFilesToConvert()
		if err != nil {
			t.Fatalf("findHTMLFilesToConvert with count limit failed: %v", err)
		}

		if len(files) > 2 {
			t.Errorf("Expected at most 2 files with count limit, got %d", len(files))
		}
	})
}

func TestGenerateOutputPath(t *testing.T) {
	tests := []struct {
		name         string
		inputFile    string
		outputDir    string
		format       string
		expectedName string
	}{
		{
			name:         "basic HTML file with output dir",
			inputFile:    "/path/to/20231215_142030_post.html",
			outputDir:    "/output",
			format:       "md",
			expectedName: "20231215_142030_post.md",
		},
		{
			name:         "HTML file without output dir",
			inputFile:    "/path/to/article.html",
			outputDir:    "",
			format:       "txt",
			expectedName: "article.txt",
		},
		{
			name:         "uppercase HTML extension",
			inputFile:    "/path/to/post.HTML",
			outputDir:    "/output",
			format:       "html",
			expectedName: "post.html",
		},
	}

	// Save original format
	originalFormat := convertFormat
	defer func() {
		convertFormat = originalFormat
	}()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			convertFormat = tt.format
			result := generateOutputPath(tt.inputFile, tt.outputDir)

			expectedPath := tt.expectedName
			if tt.outputDir != "" {
				expectedPath = filepath.Join(tt.outputDir, tt.expectedName)
			} else {
				expectedPath = filepath.Join(filepath.Dir(tt.inputFile), tt.expectedName)
			}

			if result != expectedPath {
				t.Errorf("Expected path %q, got %q", expectedPath, result)
			}
		})
	}
}

func TestProcessConversion(t *testing.T) {
	tempDir := t.TempDir()
	outputDir := filepath.Join(tempDir, "output")

	// Create test HTML files
	testFiles := map[string]string{
		"20231215_142030_post1.html": `<!DOCTYPE html>
<html>
<head><title>Test Post 1</title></head>
<body><h1>Test Post 1</h1><p>Content for post 1</p></body>
</html>`,
		"20231216_100000_post2.html": `<!DOCTYPE html>
<html>
<head><title>Test Post 2</title></head>
<body><h1>Test Post 2</h1><p>Content for post 2</p></body>
</html>`,
	}

	for filename, content := range testFiles {
		filePath := filepath.Join(tempDir, filename)
		err := os.WriteFile(filePath, []byte(content), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", filename, err)
		}
	}

	// Save original values
	originalProcessFolder := processFolder
	originalProcessFile := processFile
	originalProcessUrl := processUrl
	originalConvertFormat := convertFormat
	originalFetcher := fetcher

	// Set up test values
	processFolder = tempDir
	processFile = ""
	processUrl = "https://example.substack.com"
	convertFormat = "md"

	// Create a mock fetcher for testing
	fetcher = lib.NewFetcher()

	// Restore original values after test
	defer func() {
		processFolder = originalProcessFolder
		processFile = originalProcessFile
		processUrl = originalProcessUrl
		convertFormat = originalConvertFormat
		fetcher = originalFetcher
	}()

	t.Run("successful conversion", func(t *testing.T) {
		result, err := processConversion(outputDir)
		if err != nil {
			t.Fatalf("processConversion failed: %v", err)
		}

		if result.TotalFiles != 2 {
			t.Errorf("Expected 2 total files, got %d", result.TotalFiles)
		}

		if result.ProcessedFiles != 2 {
			t.Errorf("Expected 2 processed files, got %d", result.ProcessedFiles)
		}

		if len(result.ConvertedFiles) != 2 {
			t.Errorf("Expected 2 converted files, got %d", len(result.ConvertedFiles))
		}

		if len(result.FailedFiles) != 0 {
			t.Errorf("Expected 0 failed files, got %d: %v", len(result.FailedFiles), result.FailedFiles)
		}

		// Verify converted files exist
		for _, convertedFile := range result.ConvertedFiles {
			if _, err := os.Stat(convertedFile); os.IsNotExist(err) {
				t.Errorf("Converted file does not exist: %s", convertedFile)
			}

			// Verify content
			content, err := os.ReadFile(convertedFile)
			if err != nil {
				t.Errorf("Failed to read converted file %s: %v", convertedFile, err)
				continue
			}

			contentStr := string(content)
			if !strings.Contains(contentStr, "# Test Post") {
				t.Errorf("Converted file %s does not contain expected title format", convertedFile)
			}
		}
	})

	t.Run("empty directory", func(t *testing.T) {
		emptyDir := t.TempDir()
		processFolder = emptyDir

		result, err := processConversion(outputDir)
		if err != nil {
			t.Fatalf("processConversion on empty directory failed: %v", err)
		}

		if result.TotalFiles != 0 {
			t.Errorf("Expected 0 files in empty directory, got %d", result.TotalFiles)
		}
	})
}

func TestConversionResultStruct(t *testing.T) {
	result := &ConversionResult{
		TotalFiles:     5,
		ProcessedFiles: 3,
		ConvertedFiles: []string{"file1.md", "file2.md", "file3.md"},
		FailedFiles:    []string{"file4.html", "file5.html"},
	}

	if result.TotalFiles != 5 {
		t.Errorf("Expected TotalFiles to be 5, got %d", result.TotalFiles)
	}

	if result.ProcessedFiles != 3 {
		t.Errorf("Expected ProcessedFiles to be 3, got %d", result.ProcessedFiles)
	}

	if len(result.ConvertedFiles) != 3 {
		t.Errorf("Expected 3 converted files, got %d", len(result.ConvertedFiles))
	}

	if len(result.FailedFiles) != 2 {
		t.Errorf("Expected 2 failed files, got %d", len(result.FailedFiles))
	}
}

func TestSkipAlreadyConverted(t *testing.T) {
	tempDir := t.TempDir()

	// Create an HTML file
	htmlFile := filepath.Join(tempDir, "test.html")
	err := os.WriteFile(htmlFile, []byte("<html><body>test</body></html>"), 0644)
	if err != nil {
		t.Fatalf("Failed to create HTML file: %v", err)
	}

	// Create a corresponding converted file
	convertedFile := filepath.Join(tempDir, "test.md")
	err = os.WriteFile(convertedFile, []byte("# Test\n\ntest"), 0644)
	if err != nil {
		t.Fatalf("Failed to create converted file: %v", err)
	}

	// Save original values
	originalProcessFolder := processFolder
	originalConvertFormat := convertFormat
	originalConvertOutputDir := convertOutputDir

	// Set up test values
	processFolder = tempDir
	convertFormat = "md"
	convertOutputDir = ""

	// Restore original values after test
	defer func() {
		processFolder = originalProcessFolder
		convertFormat = originalConvertFormat
		convertOutputDir = originalConvertOutputDir
	}()

	files, err := findHTMLFilesToConvert()
	if err != nil {
		t.Fatalf("findHTMLFilesToConvert failed: %v", err)
	}

	// Should find no files since the converted version already exists
	if len(files) != 0 {
		t.Errorf("Expected 0 files (already converted), got %d: %v", len(files), files)
	}
}
