package lib

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFilterExistingHTMLFiles(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()

	// Create test HTML files
	htmlFiles := []string{
		filepath.Join(tempDir, "20250610_170123_test-post-1.html"),
		filepath.Join(tempDir, "20250610_170124_test-post-2.html"),
		filepath.Join(tempDir, "simple-post.html"),
	}

	for _, file := range htmlFiles {
		err := os.WriteFile(file, []byte("<html><body>test</body></html>"), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	// Test with no existing directories - should return all files
	filtered, err := FilterExistingHTMLFiles(htmlFiles, tempDir, "https://example.substack.com")
	if err != nil {
		t.Fatalf("FilterExistingHTMLFiles failed: %v", err)
	}

	if len(filtered) != 3 {
		t.Errorf("Expected 3 files, got %d", len(filtered))
	}

	// Create a processed directory for the first file
	processedDir := filepath.Join(tempDir, "20250610_170123_test-post-1")
	err = os.MkdirAll(processedDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create processed directory: %v", err)
	}

	// Create index.html in the processed directory
	indexPath := filepath.Join(processedDir, "index.html")
	err = os.WriteFile(indexPath, []byte("<html><body>processed</body></html>"), 0644)
	if err != nil {
		t.Fatalf("Failed to create index.html: %v", err)
	}

	// Test with one existing directory - should return 2 files
	filtered, err = FilterExistingHTMLFiles(htmlFiles, tempDir, "https://example.substack.com")
	if err != nil {
		t.Fatalf("FilterExistingHTMLFiles failed: %v", err)
	}

	if len(filtered) != 2 {
		t.Errorf("Expected 2 files after filtering, got %d", len(filtered))
	}

	// Verify the first file was excluded
	for _, file := range filtered {
		if filepath.Base(file) == "20250610_170123_test-post-1.html" {
			t.Errorf("Expected first file to be filtered out, but it was included")
		}
	}
}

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
			result := ExtractSlugFromFilename(tt.filename)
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
			result := ExtractDateFromFilename(tt.filename)
			if result != tt.expectedDate {
				t.Errorf("ExtractDateFromFilename(%q) = %q, want %q", tt.filename, result, tt.expectedDate)
			}
		})
	}
}

func TestCheckPostDirectoryExists(t *testing.T) {
	tempDir := t.TempDir()

	// Test non-existent directory
	exists, err := checkPostDirectoryExists(filepath.Join(tempDir, "nonexistent"))
	if err != nil {
		t.Errorf("checkPostDirectoryExists should not return error for non-existent directory: %v", err)
	}
	if exists {
		t.Errorf("checkPostDirectoryExists should return false for non-existent directory")
	}

	// Test directory without index.html
	dirWithoutIndex := filepath.Join(tempDir, "without-index")
	err = os.MkdirAll(dirWithoutIndex, 0755)
	if err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	exists, err = checkPostDirectoryExists(dirWithoutIndex)
	if err != nil {
		t.Errorf("checkPostDirectoryExists should not return error: %v", err)
	}
	if exists {
		t.Errorf("checkPostDirectoryExists should return false for directory without index.html")
	}

	// Test directory with index.html
	dirWithIndex := filepath.Join(tempDir, "with-index")
	err = os.MkdirAll(dirWithIndex, 0755)
	if err != nil {
		t.Fatalf("Failed to create test directory: %v", err)
	}

	indexPath := filepath.Join(dirWithIndex, "index.html")
	err = os.WriteFile(indexPath, []byte("<html></html>"), 0644)
	if err != nil {
		t.Fatalf("Failed to create index.html: %v", err)
	}

	exists, err = checkPostDirectoryExists(dirWithIndex)
	if err != nil {
		t.Errorf("checkPostDirectoryExists should not return error: %v", err)
	}
	if !exists {
		t.Errorf("checkPostDirectoryExists should return true for directory with index.html")
	}
}
