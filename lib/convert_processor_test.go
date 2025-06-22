package lib

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewConvertProcessor(t *testing.T) {
	tests := []struct {
		name        string
		folder      string
		baseURL     string
		shouldError bool
	}{
		{
			name:        "valid folder and URL",
			folder:      ".",
			baseURL:     "https://example.substack.com",
			shouldError: false,
		},
		{
			name:        "non-existent folder",
			folder:      "/non/existent/path",
			baseURL:     "https://example.substack.com",
			shouldError: true,
		},
		{
			name:        "empty baseURL should work",
			folder:      ".",
			baseURL:     "",
			shouldError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			processor, err := NewConvertProcessor(tt.folder, tt.baseURL, nil)

			if tt.shouldError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if processor == nil {
				t.Errorf("Expected processor but got nil")
			}

			if processor.folder != tt.folder {
				t.Errorf("Expected folder %s, got %s", tt.folder, processor.folder)
			}

			if processor.baseURL != tt.baseURL {
				t.Errorf("Expected baseURL %s, got %s", tt.baseURL, processor.baseURL)
			}
		})
	}
}

func TestConvertProcessor_findHTMLFilesToConvert(t *testing.T) {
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

	processor, err := NewConvertProcessor(tempDir, "https://example.substack.com", nil)
	if err != nil {
		t.Fatalf("Failed to create processor: %v", err)
	}

	t.Run("find all HTML files", func(t *testing.T) {
		files, err := processor.findHTMLFilesToConvert("", "md", "")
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
		specificFile := "20231215_142030_post1.html"
		files, err := processor.findHTMLFilesToConvert(specificFile, "md", "")
		if err != nil {
			t.Fatalf("findHTMLFilesToConvert with specific file failed: %v", err)
		}

		if len(files) != 1 {
			t.Errorf("Expected 1 file when specifying specific file, got %d", len(files))
		}

		if len(files) > 0 && filepath.Base(files[0]) != specificFile {
			t.Errorf("Expected specific file %s, got %s", specificFile, filepath.Base(files[0]))
		}
	})

	t.Run("specific file not found", func(t *testing.T) {
		_, err := processor.findHTMLFilesToConvert("non-existent.html", "md", "")
		if err == nil {
			t.Errorf("Expected error for non-existent file")
		}
	})

	t.Run("non-HTML file", func(t *testing.T) {
		_, err := processor.findHTMLFilesToConvert("regular-file.txt", "md", "")
		if err == nil {
			t.Errorf("Expected error for non-HTML file")
		}
	})
}

func TestConvertProcessor_generateOutputPath(t *testing.T) {
	tempDir := t.TempDir()
	processor, err := NewConvertProcessor(tempDir, "https://example.substack.com", nil)
	if err != nil {
		t.Fatalf("Failed to create processor: %v", err)
	}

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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := processor.generateOutputPath(tt.inputFile, tt.outputDir, tt.format)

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

func TestConvertProcessor_ProcessFiles(t *testing.T) {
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

	// Create a mock fetcher for testing
	mockFetcher := NewFetcher()

	processor, err := NewConvertProcessor(tempDir, "https://example.substack.com", mockFetcher)
	if err != nil {
		t.Fatalf("Failed to create processor: %v", err)
	}

	t.Run("successful conversion", func(t *testing.T) {
		options := ConvertOptions{
			SpecificFile: "",
			Count:        0,
			Format:       "md",
			OutputDir:    outputDir,
		}

		result, err := processor.ProcessFiles(options)
		if err != nil {
			t.Fatalf("ProcessFiles failed: %v", err)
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

			// Verify content (note: no title should be added since withTitle=false)
			content, err := os.ReadFile(convertedFile)
			if err != nil {
				t.Errorf("Failed to read converted file %s: %v", convertedFile, err)
				continue
			}

			contentStr := string(content)
			// Since withTitle=false, we should NOT see the title being added
			if strings.HasPrefix(contentStr, "# Test Post") {
				t.Errorf("Converted file %s should not have title prefix when withTitle=false", convertedFile)
			}
		}
	})

	t.Run("conversion with count limit", func(t *testing.T) {
		options := ConvertOptions{
			SpecificFile: "",
			Count:        1,
			Format:       "txt",
			OutputDir:    outputDir,
		}

		result, err := processor.ProcessFiles(options)
		if err != nil {
			t.Fatalf("ProcessFiles with count limit failed: %v", err)
		}

		if result.TotalFiles > 1 {
			t.Errorf("Expected at most 1 file with count limit, got %d", result.TotalFiles)
		}
	})

	t.Run("specific file conversion", func(t *testing.T) {
		options := ConvertOptions{
			SpecificFile: "20231215_142030_post1.html",
			Count:        0,
			Format:       "html",
			OutputDir:    outputDir,
		}

		result, err := processor.ProcessFiles(options)
		if err != nil {
			t.Fatalf("ProcessFiles with specific file failed: %v", err)
		}

		if result.TotalFiles != 1 {
			t.Errorf("Expected 1 file when processing specific file, got %d", result.TotalFiles)
		}
	})

	t.Run("empty directory", func(t *testing.T) {
		emptyDir := t.TempDir()
		emptyProcessor, err := NewConvertProcessor(emptyDir, "https://example.substack.com", mockFetcher)
		if err != nil {
			t.Fatalf("Failed to create processor for empty directory: %v", err)
		}

		options := ConvertOptions{
			SpecificFile: "",
			Count:        0,
			Format:       "md",
			OutputDir:    outputDir,
		}

		result, err := emptyProcessor.ProcessFiles(options)
		if err != nil {
			t.Fatalf("ProcessFiles on empty directory failed: %v", err)
		}

		if result.TotalFiles != 0 {
			t.Errorf("Expected 0 files in empty directory, got %d", result.TotalFiles)
		}
	})
}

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
			err := ValidateOutputDirectory(outputDir)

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

func TestConvertProcessor_GetFilesToProcess(t *testing.T) {
	tempDir := t.TempDir()

	// Create test HTML files
	testFiles := []string{
		"post1.html",
		"post2.html",
		"index.html", // Should be filtered out
	}

	for _, file := range testFiles {
		filePath := filepath.Join(tempDir, file)
		err := os.WriteFile(filePath, []byte("<html></html>"), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
	}

	processor, err := NewConvertProcessor(tempDir, "https://example.substack.com", nil)
	if err != nil {
		t.Fatalf("Failed to create processor: %v", err)
	}

	options := ConvertOptions{
		SpecificFile: "",
		Count:        0,
		Format:       "md",
		OutputDir:    "",
	}

	files, err := processor.GetFilesToProcess(options)
	if err != nil {
		t.Fatalf("GetFilesToProcess failed: %v", err)
	}

	// Should find 2 files (post1.html, post2.html) but not index.html
	expectedCount := 2
	if len(files) != expectedCount {
		t.Errorf("Expected %d files, got %d: %v", expectedCount, len(files), files)
	}
}

func TestConvertProcessor_SkipAlreadyConverted(t *testing.T) {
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

	processor, err := NewConvertProcessor(tempDir, "https://example.substack.com", nil)
	if err != nil {
		t.Fatalf("Failed to create processor: %v", err)
	}

	files, err := processor.findHTMLFilesToConvert("", "md", "")
	if err != nil {
		t.Fatalf("findHTMLFilesToConvert failed: %v", err)
	}

	// Should find no files since the converted version already exists
	if len(files) != 0 {
		t.Errorf("Expected 0 files (already converted), got %d: %v", len(files), files)
	}
}
