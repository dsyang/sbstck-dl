package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexferrari88/sbstck-dl/lib"
)

func TestExtractSlugFromFilename(t *testing.T) {
	tests := []struct {
		filename string
		expected string
	}{
		{"20231215_142030_my-post-slug", "my-post-slug"},
		{"20240101_000000_another-post", "another-post"},
		{"simple-post", "simple-post"},
		{"post-without-date", "post-without-date"},
		{"20231215_142030_complex-post-title-with-dashes", "complex-post-title-with-dashes"},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := lib.ExtractSlugFromFilename(tt.filename)
			if result != tt.expected {
				t.Errorf("ExtractSlugFromFilename(%q) = %q, want %q", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestExtractDateFromFilename(t *testing.T) {
	tests := []struct {
		filename     string
		expectedDate string
	}{
		{"20231215_142030_my-post-slug", "2023-12-15T14:20:30Z"},
		{"20240101_000000_another-post", "2024-01-01T00:00:00Z"},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := lib.ExtractDateFromFilename(tt.filename)
			if result != tt.expectedDate {
				t.Errorf("ExtractDateFromFilename(%q) = %q, want %q", tt.filename, result, tt.expectedDate)
			}
		})
	}
}

func TestConvertHTMLFileToPost(t *testing.T) {
	// Create a temporary HTML file for testing
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "20231215_142030_test-post.html")

	htmlContent := `<!DOCTYPE html>
<html>
<head>
    <title>Test Post Title</title>
</head>
<body>
    <h1>Test Post Title</h1>
    <p>This is test content with <strong>formatting</strong>.</p>
    <img src="https://example.com/image.jpg" alt="Test Image">
</body>
</html>`

	err := os.WriteFile(testFile, []byte(htmlContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test the conversion
	post, err := convertHTMLFileToPost(testFile, "https://example.substack.com")
	if err != nil {
		t.Fatalf("convertHTMLFileToPost failed: %v", err)
	}

	// Verify the post fields
	if post.Title != "Test Post Title" {
		t.Errorf("Expected title 'Test Post Title', got %q", post.Title)
	}

	if post.Slug != "test-post" {
		t.Errorf("Expected slug 'test-post', got %q", post.Slug)
	}

	if post.PostDate != "2023-12-15T14:20:30Z" {
		t.Errorf("Expected date '2023-12-15T14:20:30Z', got %q", post.PostDate)
	}

	if post.CanonicalUrl != "https://example.substack.com/p/test-post" {
		t.Errorf("Expected canonical URL 'https://example.substack.com/p/test-post', got %q", post.CanonicalUrl)
	}

	if !strings.Contains(post.BodyHTML, "test content") {
		t.Errorf("Expected body to contain 'test content', got %q", post.BodyHTML)
	}

	if post.Type != "newsletter" {
		t.Errorf("Expected type 'newsletter', got %q", post.Type)
	}
}

func TestFindHTMLFilesToProcess(t *testing.T) {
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

	// Test finding all HTML files
	files, err := findHTMLFilesToProcess(tempDir, "")
	if err != nil {
		t.Fatalf("findHTMLFilesToProcess failed: %v", err)
	}

	// Should find 3 files: post1.html, post2.html, post3.HTML
	// Should exclude: index.html, original.html, regular-file.txt
	expectedCount := 3
	if len(files) != expectedCount {
		t.Errorf("Expected %d files, got %d: %v", expectedCount, len(files), files)
	}

	// Verify specific files are included/excluded
	fileNames := make(map[string]bool)
	for _, file := range files {
		fileNames[filepath.Base(file)] = true
	}

	expectedFiles := []string{"20231215_142030_post1.html", "20231216_100000_post2.html", "post3.HTML"}
	for _, expected := range expectedFiles {
		if !fileNames[expected] {
			t.Errorf("Expected file %s to be included", expected)
		}
	}

	excludedFiles := []string{"index.html", "original.html", "regular-file.txt"}
	for _, excluded := range excludedFiles {
		if fileNames[excluded] {
			t.Errorf("Expected file %s to be excluded", excluded)
		}
	}

	// Test finding specific file
	specificFile := "20231215_142030_post1.html"
	files, err = findHTMLFilesToProcess(tempDir, specificFile)
	if err != nil {
		t.Fatalf("findHTMLFilesToProcess with specific file failed: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("Expected 1 file when specifying specific file, got %d", len(files))
	}

	if len(files) > 0 && filepath.Base(files[0]) != specificFile {
		t.Errorf("Expected specific file %s, got %s", specificFile, filepath.Base(files[0]))
	}
}

func TestCountFlagLimitsFiles(t *testing.T) {
	// Create a temporary directory with multiple test files
	tempDir := t.TempDir()

	// Create 5 test HTML files
	testFiles := []string{
		"20231215_142030_post1.html",
		"20231216_100000_post2.html",
		"20231217_120000_post3.html",
		"20231218_140000_post4.html",
		"20231219_160000_post5.html",
	}

	for _, file := range testFiles {
		filePath := filepath.Join(tempDir, file)
		err := os.WriteFile(filePath, []byte("<html><title>Test</title><body>Test content</body></html>"), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
	}

	// Test without count limit - should find all 5 files
	files, err := findHTMLFilesToProcess(tempDir, "")
	if err != nil {
		t.Fatalf("findHTMLFilesToProcess failed: %v", err)
	}

	if len(files) != 5 {
		t.Errorf("Expected 5 files without count limit, got %d", len(files))
	}

	// Test with count limit of 3 - simulate what the main function does
	if len(files) > 3 {
		files = files[:3]
	}

	if len(files) != 3 {
		t.Errorf("Expected 3 files with count limit, got %d", len(files))
	}

	// Test with count limit larger than available files
	files, err = findHTMLFilesToProcess(tempDir, "")
	if err != nil {
		t.Fatalf("findHTMLFilesToProcess failed: %v", err)
	}

	if len(files) > 10 {
		files = files[:10]
	}

	if len(files) != 5 {
		t.Errorf("Expected 5 files when count limit is larger than available files, got %d", len(files))
	}
}
