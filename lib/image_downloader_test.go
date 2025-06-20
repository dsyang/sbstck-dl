package lib

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/stretchr/testify/assert"
)

func TestImageLocalizer_sanitizeFilename(t *testing.T) {
	id := &ImageDownloader{}

	tests := []struct {
		input    string
		expected string
	}{
		{"normal-filename", "normal-filename"},
		{"file with spaces", "file with spaces"},
		{"file<with>problematic:chars", "file_with_problematic_chars"},
		{"", "untitled"},
		{"   ", "untitled"},
		{"file/with\\path|chars?", "file_with_path_chars_"},
		{strings.Repeat("a", 150), strings.Repeat("a", 100)}, // Test length limit
		{"..hidden", "hidden"},
		{"file.", "file"},
	}

	for _, test := range tests {
		result := id.sanitizeFilename(test.input)
		assert.Equal(t, test.expected, result, "Failed for input: %s", test.input)
	}
}

func TestImageLocalizer_extractImageURLs(t *testing.T) {
	id := &ImageDownloader{}

	// Test HTML with various image sources
	htmlContent := `
		<div>
			<img src="https://example.com/image1.jpg" alt="Image 1">
			<img src="https://example.com/image2.png">
			<img src="https://example.com/image1.jpg" alt="Duplicate should be ignored">
			<div style="background-image: url('https://example.com/bg-image.jpg');">Background</div>
			<div style="background-image:url(https://example.com/bg-image2.png);">Background 2</div>
			<img src="" alt="Empty src should be ignored">
			<img alt="No src should be ignored">
		</div>
	`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	assert.NoError(t, err)

	urls := id.extractImageURLs(doc)

	expected := []string{
		"https://example.com/image1.jpg",
		"https://example.com/image2.png",
		"https://example.com/bg-image.jpg",
		"https://example.com/bg-image2.png",
	}

	assert.ElementsMatch(t, expected, urls)
}

func TestImageLocalizer_generateUniqueFilename(t *testing.T) {
	id := &ImageDownloader{}

	tests := []struct {
		url      string
		expected string // We'll check if it contains expected parts
	}{
		{
			"https://example.com/path/image.jpg",
			"image.jpg", // Should contain the original filename
		},
		{
			"https://example.com/path/to/complex-file_name.png",
			"complex-file_name.png",
		},
		{
			"https://example.com/no-extension",
			".jpg", // Should default to .jpg
		},
		{
			"invalid-url",
			".jpg", // Should fallback to hash-based filename
		},
	}

	for _, test := range tests {
		result := id.generateUniqueFilename(test.url)

		// All results should have a hash prefix
		assert.True(t, len(result) > 8, "Filename should have hash prefix")

		// Check if expected parts are contained
		if !strings.Contains(test.url, "invalid") && !strings.Contains(test.url, "no-extension") {
			assert.Contains(t, result, test.expected, "Should contain expected filename part")
		} else {
			assert.Contains(t, result, test.expected, "Should contain expected extension")
		}
	}
}

func TestImageLocalizer_createImageMappings(t *testing.T) {
	id := &ImageDownloader{}

	urls := []string{
		"https://example.com/image1.jpg",
		"https://example.com/image2.png",
	}

	mappings := id.createImageMappings(urls, "/test/images")

	assert.Len(t, mappings, 2)

	for i, mapping := range mappings {
		assert.Equal(t, urls[i], mapping.OriginalURL)
		assert.Contains(t, mapping.LocalPath, "/test/images/")
		assert.NotEmpty(t, mapping.FileName)
		assert.False(t, mapping.Downloaded)
		assert.Nil(t, mapping.Error)
	}
}

func TestImageLocalizer_createPostDirectory(t *testing.T) {
	id := &ImageDownloader{}

	// Test with both title and slug present - should use slug
	post := Post{
		Title: "Test Post Title",
		Slug:  "test-post-slug",
	}

	tempDir := t.TempDir()
	result := id.createPostDirectory(post, tempDir)

	// Should contain the slug (matching download command behavior)
	assert.Contains(t, result, "test-post-slug")
	assert.Contains(t, result, tempDir)

	// Test with empty slug - should fallback to title
	postWithoutSlug := Post{
		Title: "Test Post Title",
		Slug:  "",
	}

	result2 := id.createPostDirectory(postWithoutSlug, tempDir)

	// Should contain the sanitized title when slug is empty
	assert.Contains(t, result2, "Test Post Title")
	assert.Contains(t, result2, tempDir)
}

func TestExtractSlugFromURL(t *testing.T) {
	tests := []struct {
		url      string
		expected string
	}{
		{"https://example.substack.com/p/my-post-slug", "my-post-slug"},
		{"https://example.substack.com/p/my-post-slug?utm_source=test", "my-post-slug"},
		{"https://example.substack.com/p/my-post-slug#section", "my-post-slug"},
		{"https://example.substack.com/p/my-post-slug?param=value#section", "my-post-slug"},
		{"https://example.substack.com/other-page", ""},
		{"invalid-url", ""},
	}

	for _, test := range tests {
		result := extractSlugFromURL(test.url)
		assert.Equal(t, test.expected, result, "Failed for URL: %s", test.url)
	}
}
