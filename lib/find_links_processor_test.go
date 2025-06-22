package lib

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewFindLinksProcessor(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "find_links_processor_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	tests := []struct {
		name        string
		substackURL string
		folder      string
		wantError   bool
	}{
		{
			name:        "valid URL and folder",
			substackURL: "https://newsletter.pragmaticengineer.com",
			folder:      tmpDir,
			wantError:   false,
		},
		{
			name:        "invalid URL",
			substackURL: "not-a-url",
			folder:      tmpDir,
			wantError:   true,
		},
		{
			name:        "non-existent folder",
			substackURL: "https://newsletter.pragmaticengineer.com",
			folder:      "/non/existent/folder",
			wantError:   true,
		},
		{
			name:        "URL without scheme should get default https",
			substackURL: "//newsletter.pragmaticengineer.com",
			folder:      tmpDir,
			wantError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			processor, err := NewFindLinksProcessor(tt.substackURL, tt.folder)

			if tt.wantError {
				if err == nil {
					t.Errorf("NewFindLinksProcessor() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("NewFindLinksProcessor() unexpected error: %v", err)
				return
			}

			if processor == nil {
				t.Errorf("NewFindLinksProcessor() returned nil processor")
			}
		})
	}
}

func TestFindHTMLFiles(t *testing.T) {
	// Create a temporary directory with some test files
	tmpDir, err := os.MkdirTemp("", "html_files_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test files
	testFiles := []string{
		"test1.html",
		"test2.HTML", // test case sensitivity
		"test3.txt",  // should be ignored
		"test4.html",
	}

	for _, filename := range testFiles {
		file, err := os.Create(filepath.Join(tmpDir, filename))
		if err != nil {
			t.Fatal(err)
		}
		file.Close()
	}

	// Test finding HTML files
	htmlFiles, err := findHTMLFiles(tmpDir)
	if err != nil {
		t.Errorf("findHTMLFiles() error: %v", err)
		return
	}

	// Should find 3 HTML files (test1.html, test2.HTML, test4.html)
	expectedCount := 3
	if len(htmlFiles) != expectedCount {
		t.Errorf("findHTMLFiles() found %d files, expected %d", len(htmlFiles), expectedCount)
	}

	// Check that all found files have .html or .HTML extension
	for _, file := range htmlFiles {
		ext := filepath.Ext(file)
		if ext != ".html" && ext != ".HTML" {
			t.Errorf("findHTMLFiles() returned non-HTML file: %s", file)
		}
	}
}

func TestProcessFiles_EmptyFolder(t *testing.T) {
	// Create a temporary directory with no HTML files
	tmpDir, err := os.MkdirTemp("", "empty_folder_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	processor, err := NewFindLinksProcessor("https://newsletter.pragmaticengineer.com", tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	options := ProcessingOptions{
		ShowMissing: false,
	}

	result, err := processor.ProcessFiles(options)
	if err != nil {
		t.Errorf("ProcessFiles() error: %v", err)
		return
	}

	if result.TotalFiles != 0 {
		t.Errorf("ProcessFiles() TotalFiles = %d, expected 0", result.TotalFiles)
	}

	if len(result.UniqueLinks) != 0 {
		t.Errorf("ProcessFiles() found %d links, expected 0", len(result.UniqueLinks))
	}
}
