package lib

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewLocalizeImagesProcessor(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "localize_images_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	tests := []struct {
		name      string
		folder    string
		wantError bool
	}{
		{
			name:      "valid folder",
			folder:    tmpDir,
			wantError: false,
		},
		{
			name:      "non-existent folder",
			folder:    "/non/existent/folder",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			processor, err := NewLocalizeImagesProcessor(tt.folder)

			if tt.wantError {
				if err == nil {
					t.Errorf("NewLocalizeImagesProcessor() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("NewLocalizeImagesProcessor() unexpected error: %v", err)
				return
			}

			if processor == nil {
				t.Errorf("NewLocalizeImagesProcessor() returned nil processor")
			}
		})
	}
}

func TestExtractOriginalFilename(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		expected string
	}{
		{
			name:     "standard hash prefix",
			filename: "2da0880b_314ab3cd-231c-4b85-9ac0-7ba617228fa3_918x752.png",
			expected: "314ab3cd-231c-4b85-9ac0-7ba617228fa3_918x752.png",
		},
		{
			name:     "shorter hash prefix",
			filename: "abc123_image.jpg",
			expected: "image.jpg",
		},
		{
			name:     "no underscore",
			filename: "image.png",
			expected: "",
		},
		{
			name:     "underscore but no hash",
			filename: "my_image.png",
			expected: "",
		},
		{
			name:     "too short",
			filename: "ab_c.png",
			expected: "",
		},
		{
			name:     "valid hex hash",
			filename: "deadbeef_filename.png",
			expected: "filename.png",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractOriginalFilename(tt.filename)
			if result != tt.expected {
				t.Errorf("extractOriginalFilename(%q) = %q, expected %q", tt.filename, result, tt.expected)
			}
		})
	}
}

func TestIsHexString(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"abc123", true},
		{"DEADBEEF", true},
		{"abc123xyz", false},
		{"12345678", true},
		{"", true}, // empty string is technically valid
		{"ghijk", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := isHexString(tt.input)
			if result != tt.expected {
				t.Errorf("isHexString(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestExtractFilenameFromRemoteURL(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected string
	}{
		{
			name:     "Substack CDN URL with encoded original",
			url:      "https://substackcdn.com/image/fetch/w_424,c_limit,f_webp,q_auto:good,fl_progressive:steep/https%3A%2F%2Fsubstack-post-media.s3.amazonaws.com%2Fpublic%2Fimages%2F314ab3cd-231c-4b85-9ac0-7ba617228fa3_918x752.png",
			expected: "314ab3cd-231c-4b85-9ac0-7ba617228fa3_918x752.png",
		},
		{
			name:     "Direct S3 URL",
			url:      "https://substack-post-media.s3.amazonaws.com/public/images/314ab3cd-231c-4b85-9ac0-7ba617228fa3_918x752.png",
			expected: "314ab3cd-231c-4b85-9ac0-7ba617228fa3_918x752.png",
		},
		{
			name:     "Simple URL",
			url:      "https://example.com/images/test.jpg",
			expected: "test.jpg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractFilenameFromRemoteURL(tt.url)
			if result != tt.expected {
				t.Errorf("extractFilenameFromRemoteURL(%q) = %q, expected %q", tt.url, result, tt.expected)
			}
		})
	}
}

func TestExtractFilenameFromPath(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected string
	}{
		{
			name:     "simple URL",
			url:      "https://example.com/path/to/image.png",
			expected: "image.png",
		},
		{
			name:     "URL with query params",
			url:      "https://example.com/image.jpg?size=large",
			expected: "image.jpg",
		},
		{
			name:     "URL with no path",
			url:      "https://example.com",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractFilenameFromPath(tt.url)
			if result != tt.expected {
				t.Errorf("extractFilenameFromPath(%q) = %q, expected %q", tt.url, result, tt.expected)
			}
		})
	}
}

func TestLocalizeImages_ProcessFiles_EmptyFolder(t *testing.T) {
	// Create a temporary directory with no post directories
	tmpDir, err := os.MkdirTemp("", "empty_folder_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	processor, err := NewLocalizeImagesProcessor(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	options := LocalizeImagesOptions{}

	result, err := processor.ProcessFiles(options)
	if err != nil {
		t.Errorf("ProcessFiles() error: %v", err)
		return
	}

	if result.TotalFiles != 0 {
		t.Errorf("ProcessFiles() TotalFiles = %d, expected 0", result.TotalFiles)
	}
}

func TestProcessFiles_WithPostDirectory(t *testing.T) {
	// Create a temporary directory structure
	tmpDir, err := os.MkdirTemp("", "post_dir_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create post directory structure
	postDir := filepath.Join(tmpDir, "test-post")
	imagesDir := filepath.Join(postDir, "images")
	if err := os.MkdirAll(imagesDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create a local image file
	localImageName := "2da0880b_test-image_100x100.png"
	localImagePath := filepath.Join(imagesDir, localImageName)
	if err := os.WriteFile(localImagePath, []byte("fake image data"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create index.html with remote URL that should be localized
	htmlContent := `<html>
<body>
<img src="https://substackcdn.com/image/fetch/w_100/https%3A%2F%2Fsubstack-post-media.s3.amazonaws.com%2Fpublic%2Fimages%2Ftest-image_100x100.png" />
<picture>
<source srcset="https://substackcdn.com/image/fetch/w_100,f_webp/https%3A%2F%2Fsubstack-post-media.s3.amazonaws.com%2Fpublic%2Fimages%2Ftest-image_100x100.png 100w" />
</picture>
</body>
</html>`
	indexPath := filepath.Join(postDir, "index.html")
	if err := os.WriteFile(indexPath, []byte(htmlContent), 0644); err != nil {
		t.Fatal(err)
	}

	processor, err := NewLocalizeImagesProcessor(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	options := LocalizeImagesOptions{}

	result, err := processor.ProcessFiles(options)
	if err != nil {
		t.Errorf("ProcessFiles() error: %v", err)
		return
	}

	if result.TotalFiles != 1 {
		t.Errorf("ProcessFiles() TotalFiles = %d, expected 1", result.TotalFiles)
	}

	if result.ProcessedFiles != 1 {
		t.Errorf("ProcessFiles() ProcessedFiles = %d, expected 1", result.ProcessedFiles)
	}

	if result.URLsLocalized == 0 {
		t.Errorf("ProcessFiles() URLsLocalized = 0, expected > 0")
	}

	// Verify the HTML was modified
	modifiedContent, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(modifiedContent), "substackcdn.com") {
		t.Errorf("ProcessFiles() HTML still contains remote URLs")
	}

	if !strings.Contains(string(modifiedContent), "images/"+localImageName) {
		t.Errorf("ProcessFiles() HTML doesn't contain local image path")
	}
}

func TestBuildLocalImageMapping(t *testing.T) {
	// Create a temporary directory with images
	tmpDir, err := os.MkdirTemp("", "image_mapping_test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	imagesDir := filepath.Join(tmpDir, "images")
	if err := os.MkdirAll(imagesDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create test images
	testImages := []string{
		"abc12345_original-name.png",
		"def67890_another-image.jpg",
	}

	for _, img := range testImages {
		if err := os.WriteFile(filepath.Join(imagesDir, img), []byte("fake"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	processor := &LocalizeImagesProcessor{folder: tmpDir}
	mapping, err := processor.buildLocalImageMapping(imagesDir)
	if err != nil {
		t.Fatal(err)
	}

	// Check that original filenames are mapped
	if _, ok := mapping["original-name.png"]; !ok {
		t.Errorf("mapping missing original-name.png")
	}

	if _, ok := mapping["another-image.jpg"]; !ok {
		t.Errorf("mapping missing another-image.jpg")
	}

	// Check that full filenames are also mapped
	if _, ok := mapping["abc12345_original-name.png"]; !ok {
		t.Errorf("mapping missing full filename abc12345_original-name.png")
	}
}

func TestLocalizeImageURLs(t *testing.T) {
	processor := &LocalizeImagesProcessor{}

	localImages := map[string]string{
		"test-image_100x100.png": "images/abc12345_test-image_100x100.png",
	}

	tests := []struct {
		name            string
		htmlContent     string
		expectedURLs    int
		expectedLocal   int
		shouldContain   string
		shouldNotContain string
	}{
		{
			name: "srcset with CDN URL",
			htmlContent: `<img srcset="https://substackcdn.com/image/fetch/w_100,f_webp/https%3A%2F%2Fsubstack-post-media.s3.amazonaws.com%2Fpublic%2Fimages%2Ftest-image_100x100.png 100w" />`,
			expectedURLs:    1,
			expectedLocal:   1,
			shouldContain:   "images/abc12345_test-image_100x100.png",
			shouldNotContain: "substackcdn.com",
		},
		{
			name: "direct S3 URL",
			htmlContent: `<img src="https://substack-post-media.s3.amazonaws.com/public/images/test-image_100x100.png" />`,
			expectedURLs:    1,
			expectedLocal:   1,
			shouldContain:   "images/abc12345_test-image_100x100.png",
			shouldNotContain: "s3.amazonaws.com",
		},
		{
			name: "URL not in local images",
			htmlContent: `<img src="https://substack-post-media.s3.amazonaws.com/public/images/unknown.png" />`,
			expectedURLs:    1,
			expectedLocal:   0,
			shouldContain:   "s3.amazonaws.com",
			shouldNotContain: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			urlsFound, urlsLocalized, result := processor.localizeImageURLs(tt.htmlContent, localImages)

			if urlsFound != tt.expectedURLs {
				t.Errorf("localizeImageURLs() urlsFound = %d, expected %d", urlsFound, tt.expectedURLs)
			}

			if urlsLocalized != tt.expectedLocal {
				t.Errorf("localizeImageURLs() urlsLocalized = %d, expected %d", urlsLocalized, tt.expectedLocal)
			}

			if tt.shouldContain != "" && !strings.Contains(result, tt.shouldContain) {
				t.Errorf("localizeImageURLs() result should contain %q", tt.shouldContain)
			}

			if tt.shouldNotContain != "" && strings.Contains(result, tt.shouldNotContain) {
				t.Errorf("localizeImageURLs() result should not contain %q", tt.shouldNotContain)
			}
		})
	}
}

func TestIsRemoteImageURL(t *testing.T) {
	tests := []struct {
		url      string
		expected bool
	}{
		{"https://example.com/image.png", true},
		{"http://example.com/image.png", true},
		{"images/local.png", false},
		{"./local.png", false},
		{"/absolute/path.png", false},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			result := isRemoteImageURL(tt.url)
			if result != tt.expected {
				t.Errorf("isRemoteImageURL(%q) = %v, expected %v", tt.url, result, tt.expected)
			}
		})
	}
}
