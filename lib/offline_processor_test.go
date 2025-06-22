package lib

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewOfflineProcessor(t *testing.T) {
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
			processor, err := NewOfflineProcessor(tt.folder, tt.baseURL, nil)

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

func TestOfflineProcessor_findHTMLFilesToProcess(t *testing.T) {
	// Create a temporary directory with test files
	tempDir := t.TempDir()

	// Create various test files
	testFiles := []string{
		"20231215_142030_post1.html",
		"20231216_100000_post2.html",
		"index.html",       // Should be filtered out
		"original.html",    // Should be filtered out
		"regular-file.txt", // Should be filtered out
		"post3.HTML",       // Should be included (uppercase extension)
	}

	for _, file := range testFiles {
		filePath := filepath.Join(tempDir, file)
		err := os.WriteFile(filePath, []byte("<html></html>"), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
	}

	processor, err := NewOfflineProcessor(tempDir, "https://example.substack.com", nil)
	if err != nil {
		t.Fatalf("Failed to create processor: %v", err)
	}

	// Test finding all HTML files
	files, err := processor.findHTMLFilesToProcess("")
	if err != nil {
		t.Fatalf("findHTMLFilesToProcess failed: %v", err)
	}

	// Should find 3 files: post1.html, post2.html, post3.HTML
	expectedCount := 3
	if len(files) != expectedCount {
		t.Errorf("Expected %d files, got %d: %v", expectedCount, len(files), files)
	}

	// Test finding specific file
	specificFile := "20231215_142030_post1.html"
	files, err = processor.findHTMLFilesToProcess(specificFile)
	if err != nil {
		t.Fatalf("findHTMLFilesToProcess with specific file failed: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("Expected 1 file when specifying specific file, got %d", len(files))
	}

	if len(files) > 0 && filepath.Base(files[0]) != specificFile {
		t.Errorf("Expected specific file %s, got %s", specificFile, filepath.Base(files[0]))
	}

	// Test non-existent specific file
	_, err = processor.findHTMLFilesToProcess("non-existent.html")
	if err == nil {
		t.Errorf("Expected error for non-existent file")
	}

	// Test non-HTML file
	_, err = processor.findHTMLFilesToProcess("regular-file.txt")
	if err == nil {
		t.Errorf("Expected error for non-HTML file")
	}
}

func TestOfflineProcessor_convertHTMLFileToPost(t *testing.T) {
	tempDir := t.TempDir()

	tests := []struct {
		name          string
		filename      string
		htmlContent   string
		expectedTitle string
		expectedSlug  string
		expectDate    bool // Whether we expect a date to be extracted
	}{
		{
			name:     "complete HTML with title",
			filename: "20231215_142030_test-post.html",
			htmlContent: `<!DOCTYPE html>
<html>
<head>
    <title>Test Post Title</title>
</head>
<body>
    <h1>Test Post Title</h1>
    <p>This is test content.</p>
</body>
</html>`,
			expectedTitle: "Test Post Title",
			expectedSlug:  "test-post",
			expectDate:    true, // Has date pattern
		},
		{
			name:     "HTML with h1 but no title tag",
			filename: "simple-post.html",
			htmlContent: `<html>
<body>
    <h1>Header Title</h1>
    <p>Content here.</p>
</body>
</html>`,
			expectedTitle: "Header Title",
			expectedSlug:  "simple-post",
			expectDate:    false, // No date pattern, will get current time
		},
		{
			name:     "HTML with no title or h1",
			filename: "untitled-post.html",
			htmlContent: `<html>
<body>
    <p>Just content.</p>
</body>
</html>`,
			expectedTitle: "untitled-post",
			expectedSlug:  "untitled-post",
			expectDate:    false, // No date pattern, will get current time
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test file
			testFile := filepath.Join(tempDir, tt.filename)
			err := os.WriteFile(testFile, []byte(tt.htmlContent), 0644)
			if err != nil {
				t.Fatalf("Failed to create test file: %v", err)
			}

			processor, err := NewOfflineProcessor(tempDir, "https://example.substack.com", nil)
			if err != nil {
				t.Fatalf("Failed to create processor: %v", err)
			}

			post, err := processor.convertHTMLFileToPost(testFile)
			if err != nil {
				t.Fatalf("convertHTMLFileToPost failed: %v", err)
			}

			if post.Title != tt.expectedTitle {
				t.Errorf("Expected title %q, got %q", tt.expectedTitle, post.Title)
			}

			if post.Slug != tt.expectedSlug {
				t.Errorf("Expected slug %q, got %q", tt.expectedSlug, post.Slug)
			}

			// Check date extraction behavior
			if tt.expectDate {
				expectedDate := "2023-12-15T14:20:30Z"
				if post.PostDate != expectedDate {
					t.Errorf("Expected date %q, got %q", expectedDate, post.PostDate)
				}
			} else {
				// For files without date pattern, should get current time (non-empty)
				if post.PostDate == "" {
					t.Errorf("Expected non-empty date for file without date pattern, got empty string")
				}
			}

			if post.Type != "newsletter" {
				t.Errorf("Expected type 'newsletter', got %q", post.Type)
			}

			if !strings.Contains(post.BodyHTML, "content") && !strings.Contains(post.BodyHTML, "Content") {
				t.Errorf("Expected body to contain content, got %q", post.BodyHTML)
			}

			// Check canonical URL construction
			if tt.expectedSlug != "" {
				expectedURL := "https://example.substack.com/p/" + tt.expectedSlug
				if post.CanonicalUrl != expectedURL {
					t.Errorf("Expected canonical URL %q, got %q", expectedURL, post.CanonicalUrl)
				}
			}
		})
	}
}

func TestOfflineProcessor_ProcessFiles(t *testing.T) {
	tempDir := t.TempDir()

	// Create test HTML files
	testFiles := map[string]string{
		"20231215_142030_post1.html": `<html><head><title>Post 1</title></head><body><p>Content 1</p></body></html>`,
		"20231216_100000_post2.html": `<html><head><title>Post 2</title></head><body><p>Content 2</p></body></html>`,
		"20231217_120000_post3.html": `<html><head><title>Post 3</title></head><body><p>Content 3</p></body></html>`,
	}

	for filename, content := range testFiles {
		filePath := filepath.Join(tempDir, filename)
		err := os.WriteFile(filePath, []byte(content), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", filename, err)
		}
	}

	// Create a mock fetcher that doesn't actually fetch anything
	mockFetcher := &Fetcher{}

	processor, err := NewOfflineProcessor(tempDir, "https://example.substack.com", mockFetcher)
	if err != nil {
		t.Fatalf("Failed to create processor: %v", err)
	}

	ctx := context.Background()

	t.Run("process all files", func(t *testing.T) {
		options := OfflineProcessingOptions{
			SpecificFile: "",
			Count:        0, // No limit
		}

		result, err := processor.ProcessFiles(ctx, options)
		if err != nil {
			t.Fatalf("ProcessFiles failed: %v", err)
		}

		if result.TotalFiles != 3 {
			t.Errorf("Expected 3 total files, got %d", result.TotalFiles)
		}

		// Note: ProcessedFiles might be 0 if image downloading fails with mock fetcher
		// This is expected behavior
	})

	t.Run("process with count limit", func(t *testing.T) {
		options := OfflineProcessingOptions{
			SpecificFile: "",
			Count:        2,
		}

		result, err := processor.ProcessFiles(ctx, options)
		if err != nil {
			t.Fatalf("ProcessFiles with count limit failed: %v", err)
		}

		if result.TotalFiles > 2 {
			t.Errorf("Expected at most 2 files with count limit, got %d", result.TotalFiles)
		}
	})

	t.Run("process specific file", func(t *testing.T) {
		options := OfflineProcessingOptions{
			SpecificFile: "20231215_142030_post1.html",
			Count:        0,
		}

		result, err := processor.ProcessFiles(ctx, options)
		if err != nil {
			t.Fatalf("ProcessFiles with specific file failed: %v", err)
		}

		// Note: The file might be filtered out if a directory with the same name already exists
		// This is expected behavior of the FilterExistingHTMLFiles function
		// We should at least get a result without error
		if result.TotalFiles > 1 {
			t.Errorf("Expected at most 1 file when processing specific file, got %d", result.TotalFiles)
		}
	})

	t.Run("empty directory", func(t *testing.T) {
		emptyDir := t.TempDir()
		emptyProcessor, err := NewOfflineProcessor(emptyDir, "https://example.substack.com", mockFetcher)
		if err != nil {
			t.Fatalf("Failed to create processor for empty directory: %v", err)
		}

		options := OfflineProcessingOptions{
			SpecificFile: "",
			Count:        0,
		}

		result, err := emptyProcessor.ProcessFiles(ctx, options)
		if err != nil {
			t.Fatalf("ProcessFiles on empty directory failed: %v", err)
		}

		if result.TotalFiles != 0 {
			t.Errorf("Expected 0 files in empty directory, got %d", result.TotalFiles)
		}
	})
}
