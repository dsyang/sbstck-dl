package lib

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test data
const (
	testHTMLWithLinks = `
		<html>
		<head><title>Test Post</title></head>
		<body>
			<h1>Test Post Content</h1>
			<p>Check out this great post: <a href="https://example.substack.com/p/great-post">Great Post</a></p>
			<p>Also see: <a href="https://www.another.substack.com/p/another-post-123">Another Post</a></p>
			<p>External link: <a href="https://google.com">Google</a></p>
			<p>Plain text link: https://plaintext.substack.com/p/plain-post</p>
			<p>Invalid: https://notsubstack.com/p/invalid</p>
		</body>
		</html>
	`

	testHTMLNoLinks = `
		<html>
		<head><title>Test Post</title></head>
		<body>
			<h1>Test Post Content</h1>
			<p>This post has no Substack links.</p>
			<p>Just some regular content and <a href="https://google.com">external links</a>.</p>
		</body>
		</html>
	`

	testMarkdownWithLinks = `
# Test Markdown Post

This is a test post with some links:

- Check out [this post](https://markdown.substack.com/p/test-post)
- Also see https://direct.substack.com/p/direct-link
- Invalid link: https://notsubstack.com/invalid
- Another valid one: https://valid.substack.com/p/valid-post-with-params?utm_source=test
`

	testTextWithLinks = `
Test Text Post

Here are some links:
https://text.substack.com/p/text-post
https://another.substack.com/p/another-text-post

Invalid: https://notsubstack.com/invalid
`

	testMalformedHTML = `
		<html>
		<head><title>Malformed</title>
		<body>
			<p>Missing closing tags
			<a href="https://malformed.substack.com/p/test-post">Link</a>
		</body>
	`
)

func TestNewLinkExtractor(t *testing.T) {
	extractor := NewLinkExtractor()

	require.NotNil(t, extractor)
	require.NotNil(t, extractor.substackPostRegex)

	// Test that the regex was compiled successfully
	testURL := "https://example.substack.com/p/test-post"
	matches := extractor.substackPostRegex.FindStringSubmatch(testURL)
	assert.Len(t, matches, 3)                // Full match + 2 capture groups
	assert.Equal(t, "example", matches[1])   // author
	assert.Equal(t, "test-post", matches[2]) // post slug
}

func TestParseSubstackURL(t *testing.T) {
	extractor := NewLinkExtractor()
	sourceFile := "/test/source.html"

	tests := []struct {
		name     string
		url      string
		expected *DiscoveredLink
	}{
		{
			name: "basic substack URL",
			url:  "https://example.substack.com/p/test-post",
			expected: &DiscoveredLink{
				URL:        "https://example.substack.com/p/test-post",
				SourceFile: sourceFile,
				Author:     "example",
				PostSlug:   "test-post",
			},
		},
		{
			name: "substack URL with www",
			url:  "https://www.example.substack.com/p/test-post",
			expected: &DiscoveredLink{
				URL:        "https://example.substack.com/p/test-post",
				SourceFile: sourceFile,
				Author:     "example",
				PostSlug:   "test-post",
			},
		},
		{
			name: "substack URL with parameters",
			url:  "https://example.substack.com/p/test-post?utm_source=test&ref=share",
			expected: &DiscoveredLink{
				URL:        "https://example.substack.com/p/test-post",
				SourceFile: sourceFile,
				Author:     "example",
				PostSlug:   "test-post",
			},
		},
		{
			name: "substack URL with dashes and underscores",
			url:  "https://test-author_123.substack.com/p/my-test_post-123",
			expected: &DiscoveredLink{
				URL:        "https://test-author_123.substack.com/p/my-test_post-123",
				SourceFile: sourceFile,
				Author:     "test-author_123",
				PostSlug:   "my-test_post-123",
			},
		},
		{
			name: "URL with trailing punctuation",
			url:  "https://example.substack.com/p/test-post.",
			expected: &DiscoveredLink{
				URL:        "https://example.substack.com/p/test-post",
				SourceFile: sourceFile,
				Author:     "example",
				PostSlug:   "test-post",
			},
		},
		{
			name:     "non-substack URL",
			url:      "https://google.com/search",
			expected: nil,
		},
		{
			name:     "substack URL without /p/ path",
			url:      "https://example.substack.com/about",
			expected: nil,
		},
		{
			name:     "invalid URL format",
			url:      "not-a-url",
			expected: nil,
		},
		{
			name:     "empty URL",
			url:      "",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractor.parseSubstackURL(tt.url, sourceFile)

			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				require.NotNil(t, result)
				assert.Equal(t, tt.expected.URL, result.URL)
				assert.Equal(t, tt.expected.SourceFile, result.SourceFile)
				assert.Equal(t, tt.expected.Author, result.Author)
				assert.Equal(t, tt.expected.PostSlug, result.PostSlug)
			}
		})
	}
}

func TestExtractLinksFromHTML(t *testing.T) {
	extractor := NewLinkExtractor()
	sourceFile := "/test/source.html"

	t.Run("HTML with multiple links", func(t *testing.T) {
		links, err := extractor.extractLinksFromHTML(testHTMLWithLinks, sourceFile)
		require.NoError(t, err)

		// Should find 3 valid Substack links
		assert.Len(t, links, 3)

		// Check that we found the expected URLs
		urls := make([]string, len(links))
		for i, link := range links {
			urls[i] = link.URL
		}

		expectedURLs := []string{
			"https://example.substack.com/p/great-post",
			"https://another.substack.com/p/another-post-123",
			"https://plaintext.substack.com/p/plain-post",
		}

		for _, expectedURL := range expectedURLs {
			assert.Contains(t, urls, expectedURL)
		}

		// Verify metadata is correct
		for _, link := range links {
			assert.Equal(t, sourceFile, link.SourceFile)
			assert.NotEmpty(t, link.Author)
			assert.NotEmpty(t, link.PostSlug)
		}
	})

	t.Run("HTML with no Substack links", func(t *testing.T) {
		links, err := extractor.extractLinksFromHTML(testHTMLNoLinks, sourceFile)
		require.NoError(t, err)
		assert.Len(t, links, 0)
	})

	t.Run("malformed HTML", func(t *testing.T) {
		links, err := extractor.extractLinksFromHTML(testMalformedHTML, sourceFile)
		require.NoError(t, err)

		// Should still find the link despite malformed HTML
		assert.Len(t, links, 1)
		assert.Equal(t, "https://malformed.substack.com/p/test-post", links[0].URL)
	})

	t.Run("empty HTML", func(t *testing.T) {
		links, err := extractor.extractLinksFromHTML("", sourceFile)
		require.NoError(t, err)
		assert.Len(t, links, 0)
	})

	t.Run("invalid HTML", func(t *testing.T) {
		invalidHTML := "<invalid>"
		links, err := extractor.extractLinksFromHTML(invalidHTML, sourceFile)
		require.NoError(t, err)
		assert.Len(t, links, 0)
	})
}

func TestExtractLinksFromText(t *testing.T) {
	extractor := NewLinkExtractor()
	sourceFile := "/test/source.md"

	t.Run("markdown with links", func(t *testing.T) {
		links, err := extractor.extractLinksFromText(testMarkdownWithLinks, sourceFile)
		require.NoError(t, err)

		// Should find 3 valid Substack links
		assert.Len(t, links, 3)

		expectedURLs := []string{
			"https://markdown.substack.com/p/test-post",
			"https://direct.substack.com/p/direct-link",
			"https://valid.substack.com/p/valid-post-with-params",
		}

		urls := make([]string, len(links))
		for i, link := range links {
			urls[i] = link.URL
		}

		for _, expectedURL := range expectedURLs {
			assert.Contains(t, urls, expectedURL)
		}
	})

	t.Run("plain text with links", func(t *testing.T) {
		links, err := extractor.extractLinksFromText(testTextWithLinks, sourceFile)
		require.NoError(t, err)

		assert.Len(t, links, 2)
		expectedURLs := []string{
			"https://text.substack.com/p/text-post",
			"https://another.substack.com/p/another-text-post",
		}

		urls := make([]string, len(links))
		for i, link := range links {
			urls[i] = link.URL
		}

		for _, expectedURL := range expectedURLs {
			assert.Contains(t, urls, expectedURL)
		}
	})

	t.Run("text with no links", func(t *testing.T) {
		text := "This is just plain text with no links."
		links, err := extractor.extractLinksFromText(text, sourceFile)
		require.NoError(t, err)
		assert.Len(t, links, 0)
	})

	t.Run("empty text", func(t *testing.T) {
		links, err := extractor.extractLinksFromText("", sourceFile)
		require.NoError(t, err)
		assert.Len(t, links, 0)
	})
}

func TestScanSingleFile(t *testing.T) {
	extractor := NewLinkExtractor()
	ctx := context.Background()

	// Create temporary directory
	tempDir, err := os.MkdirTemp("", "link-extractor-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	t.Run("scan HTML file", func(t *testing.T) {
		// Create test HTML file
		htmlFile := filepath.Join(tempDir, "test.html")
		err := os.WriteFile(htmlFile, []byte(testHTMLWithLinks), 0644)
		require.NoError(t, err)

		links, err := extractor.ScanSingleFile(ctx, htmlFile)
		require.NoError(t, err)
		assert.Len(t, links, 3)

		// Verify source file is set correctly
		for _, link := range links {
			assert.Equal(t, htmlFile, link.SourceFile)
		}
	})

	t.Run("scan markdown file", func(t *testing.T) {
		// Create test markdown file
		mdFile := filepath.Join(tempDir, "test.md")
		err := os.WriteFile(mdFile, []byte(testMarkdownWithLinks), 0644)
		require.NoError(t, err)

		links, err := extractor.ScanSingleFile(ctx, mdFile)
		require.NoError(t, err)
		assert.Len(t, links, 3)
	})

	t.Run("scan text file", func(t *testing.T) {
		// Create test text file
		txtFile := filepath.Join(tempDir, "test.txt")
		err := os.WriteFile(txtFile, []byte(testTextWithLinks), 0644)
		require.NoError(t, err)

		links, err := extractor.ScanSingleFile(ctx, txtFile)
		require.NoError(t, err)
		assert.Len(t, links, 2)
	})

	t.Run("file does not exist", func(t *testing.T) {
		nonExistentFile := filepath.Join(tempDir, "does-not-exist.html")
		_, err := extractor.ScanSingleFile(ctx, nonExistentFile)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "file does not exist")
	})

	t.Run("unsupported file format", func(t *testing.T) {
		// Create unsupported file
		unsupportedFile := filepath.Join(tempDir, "test.json")
		err := os.WriteFile(unsupportedFile, []byte(`{"test": "data"}`), 0644)
		require.NoError(t, err)

		_, err = extractor.ScanSingleFile(ctx, unsupportedFile)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unsupported file format")
	})

	t.Run("context cancellation", func(t *testing.T) {
		// Create test file
		htmlFile := filepath.Join(tempDir, "test.html")
		err := os.WriteFile(htmlFile, []byte(testHTMLWithLinks), 0644)
		require.NoError(t, err)

		// Cancel context immediately
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err = extractor.ScanSingleFile(ctx, htmlFile)
		assert.Error(t, err)
		assert.Equal(t, context.Canceled, err)
	})
}

func TestScanDirectory(t *testing.T) {
	extractor := NewLinkExtractor()
	ctx := context.Background()

	// Create temporary directory with test files
	tempDir, err := os.MkdirTemp("", "link-extractor-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create subdirectory
	subDir := filepath.Join(tempDir, "subdir")
	err = os.MkdirAll(subDir, 0755)
	require.NoError(t, err)

	// Create test files
	testFiles := map[string]string{
		"test1.html":         testHTMLWithLinks,
		"test2.html":         testHTMLNoLinks,
		"test.md":            testMarkdownWithLinks,
		"test.txt":           testTextWithLinks,
		"subdir/nested.html": testHTMLWithLinks,
		"other.json":         `{"not": "supported"}`,
	}

	for fileName, content := range testFiles {
		filePath := filepath.Join(tempDir, fileName)
		err := os.WriteFile(filePath, []byte(content), 0644)
		require.NoError(t, err)
	}

	t.Run("scan HTML files", func(t *testing.T) {
		links, err := extractor.ScanDirectory(ctx, tempDir, "html")
		require.NoError(t, err)

		// Should find links from 2 HTML files (test1.html and subdir/nested.html)
		// test2.html has no links
		assert.Len(t, links, 6) // 3 from test1.html + 3 from nested.html

		// Verify source files are set correctly
		sourceFiles := make(map[string]int)
		for _, link := range links {
			sourceFiles[filepath.Base(link.SourceFile)]++
		}

		assert.Equal(t, 3, sourceFiles["test1.html"])
		assert.Equal(t, 3, sourceFiles["nested.html"])
	})

	t.Run("scan markdown files", func(t *testing.T) {
		links, err := extractor.ScanDirectory(ctx, tempDir, "md")
		require.NoError(t, err)
		assert.Len(t, links, 3) // From test.md
	})

	t.Run("scan text files", func(t *testing.T) {
		links, err := extractor.ScanDirectory(ctx, tempDir, "txt")
		require.NoError(t, err)
		assert.Len(t, links, 2) // From test.txt
	})

	t.Run("empty directory", func(t *testing.T) {
		emptyDir := filepath.Join(tempDir, "empty")
		err := os.MkdirAll(emptyDir, 0755)
		require.NoError(t, err)

		links, err := extractor.ScanDirectory(ctx, emptyDir, "html")
		require.NoError(t, err)
		assert.Len(t, links, 0)
	})

	t.Run("invalid format", func(t *testing.T) {
		_, err := extractor.ScanDirectory(ctx, tempDir, "invalid")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid format")
	})

	t.Run("non-existent directory", func(t *testing.T) {
		_, err := extractor.ScanDirectory(ctx, "/non/existent/path", "html")
		assert.Error(t, err)
	})
}

func TestGetUniqueAuthors(t *testing.T) {
	links := []DiscoveredLink{
		{Author: "author1"},
		{Author: "author2"},
		{Author: "author1"}, // duplicate
		{Author: "author3"},
		{Author: "author2"}, // duplicate
	}

	authors := GetUniqueAuthors(links)
	assert.Len(t, authors, 3)

	expectedAuthors := []string{"author1", "author2", "author3"}
	for _, expected := range expectedAuthors {
		assert.Contains(t, authors, expected)
	}
}

func TestLinkExtractorConcurrency(t *testing.T) {
	extractor := NewLinkExtractor()
	ctx := context.Background()

	// Create temporary directory with many files to test concurrency
	tempDir, err := os.MkdirTemp("", "link-extractor-concurrency-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create 50 HTML files with links
	for i := 0; i < 50; i++ {
		fileName := filepath.Join(tempDir, fmt.Sprintf("test%d.html", i))
		content := strings.ReplaceAll(testHTMLWithLinks, "example", fmt.Sprintf("author%d", i))
		err := os.WriteFile(fileName, []byte(content), 0644)
		require.NoError(t, err)
	}

	// Scan directory - this should use concurrent processing
	links, err := extractor.ScanDirectory(ctx, tempDir, "html")
	require.NoError(t, err)

	// Should find 3 links per file * 50 files = 150 links
	assert.Len(t, links, 150)

	// Verify all links are valid
	for _, link := range links {
		assert.NotEmpty(t, link.URL)
		assert.NotEmpty(t, link.Author)
		assert.NotEmpty(t, link.PostSlug)
		assert.Contains(t, link.SourceFile, tempDir)
	}
}

// Benchmark tests
func BenchmarkParseSubstackURL(b *testing.B) {
	extractor := NewLinkExtractor()
	url := "https://example.substack.com/p/test-post"
	sourceFile := "/test/source.html"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		extractor.parseSubstackURL(url, sourceFile)
	}
}

func BenchmarkExtractLinksFromHTML(b *testing.B) {
	extractor := NewLinkExtractor()
	sourceFile := "/test/source.html"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = extractor.extractLinksFromHTML(testHTMLWithLinks, sourceFile)
	}
}
