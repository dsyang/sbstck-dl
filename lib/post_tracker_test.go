package lib

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewPostTracker(t *testing.T) {
	tracker := NewPostTracker("/test/output", "html")

	require.NotNil(t, tracker)
	assert.Equal(t, "/test/output", tracker.outputFolder)
	assert.Equal(t, "html", tracker.format)
	assert.NotNil(t, tracker.downloadedPosts)
	assert.Len(t, tracker.downloadedPosts, 0)
}

func TestPostTracker_extractSlugAndDateFromFilename(t *testing.T) {
	tracker := NewPostTracker("/test", "html")

	tests := []struct {
		name               string
		fileName           string
		expectedSlug       string
		expectedDatePrefix string
	}{
		{
			name:               "valid filename with date",
			fileName:           "20231215_143022_my-test-post.html",
			expectedSlug:       "my-test-post",
			expectedDatePrefix: "20231215_143022",
		},
		{
			name:               "valid filename with complex slug",
			fileName:           "20231215_143022_my-complex-post-with-many-dashes.html",
			expectedSlug:       "my-complex-post-with-many-dashes",
			expectedDatePrefix: "20231215_143022",
		},
		{
			name:               "filename without date prefix",
			fileName:           "my-post-without-date.html",
			expectedSlug:       "my-post-without-date",
			expectedDatePrefix: "",
		},
		{
			name:               "filename with invalid date format",
			fileName:           "invalid-date_my-post.html",
			expectedSlug:       "invalid-date_my-post",
			expectedDatePrefix: "",
		},
		{
			name:               "very short filename",
			fileName:           "short.html",
			expectedSlug:       "short",
			expectedDatePrefix: "",
		},
		{
			name:               "filename with numeric slug",
			fileName:           "20231215_143022_123456.html",
			expectedSlug:       "123456",
			expectedDatePrefix: "20231215_143022",
		},
		{
			name:               "empty filename",
			fileName:           ".html",
			expectedSlug:       "",
			expectedDatePrefix: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slug, datePrefix := tracker.extractSlugAndDateFromFilename(tt.fileName)
			assert.Equal(t, tt.expectedSlug, slug)
			assert.Equal(t, tt.expectedDatePrefix, datePrefix)
		})
	}
}

func TestIsValidDateFormat(t *testing.T) {
	tests := []struct {
		name     string
		dateStr  string
		expected bool
	}{
		{
			name:     "valid date format",
			dateStr:  "20231215_143022",
			expected: true,
		},
		{
			name:     "valid date format with zeros",
			dateStr:  "20000101_000000",
			expected: true,
		},
		{
			name:     "invalid - wrong length",
			dateStr:  "2023121_143022",
			expected: false,
		},
		{
			name:     "invalid - missing underscore",
			dateStr:  "202312151430222",
			expected: false,
		},
		{
			name:     "invalid - wrong underscore position",
			dateStr:  "2023121_5143022",
			expected: false,
		},
		{
			name:     "invalid - contains letters",
			dateStr:  "202312ab_143022",
			expected: false,
		},
		{
			name:     "invalid - contains special chars",
			dateStr:  "20231215-143022",
			expected: false,
		},
		{
			name:     "empty string",
			dateStr:  "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidDateFormat(tt.dateStr)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestPostTracker_BuildIndex(t *testing.T) {
	// Create temporary directory
	tempDir, err := os.MkdirTemp("", "post-tracker-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create test files
	testFiles := []string{
		"20231215_143022_test-post-1.html",
		"20231216_120000_test-post-2.html",
		"20231217_090000_another-post.html",
		"invalid_filename.html",
		"no-date-prefix.html",
		"20231218_150000_post-with-extension.html",
	}

	for _, fileName := range testFiles {
		filePath := filepath.Join(tempDir, fileName)
		err := os.WriteFile(filePath, []byte("<html>test content</html>"), 0644)
		require.NoError(t, err)
	}

	// Create a subdirectory with a file (should be ignored)
	subDir := filepath.Join(tempDir, "subdir")
	err = os.MkdirAll(subDir, 0755)
	require.NoError(t, err)
	err = os.WriteFile(filepath.Join(subDir, "20231219_100000_ignored.html"), []byte("content"), 0644)
	require.NoError(t, err)

	// Test BuildIndex
	tracker := NewPostTracker(tempDir, "html")
	ctx := context.Background()

	err = tracker.BuildIndex(ctx)
	require.NoError(t, err)

	// Verify the index was built correctly
	stats := tracker.GetStats()
	assert.Equal(t, 6, stats.TotalDownloaded) // All 6 files should be indexed

	// Check specific posts
	post, exists := tracker.GetDownloadedPostBySlug("test-post-1")
	assert.True(t, exists)
	assert.Equal(t, "test-post-1", post.Slug)
	assert.Equal(t, "20231215_143022", post.DatePrefix)
	assert.Equal(t, "html", post.Format)

	post, exists = tracker.GetDownloadedPostBySlug("no-date-prefix")
	assert.True(t, exists)
	assert.Equal(t, "no-date-prefix", post.Slug)
	assert.Equal(t, "", post.DatePrefix) // No date prefix
}

func TestPostTracker_BuildIndexWithCancellation(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "post-tracker-cancel-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create test file
	filePath := filepath.Join(tempDir, "20231215_143022_test-post.html")
	err = os.WriteFile(filePath, []byte("content"), 0644)
	require.NoError(t, err)

	tracker := NewPostTracker(tempDir, "html")

	// Cancel context immediately
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = tracker.BuildIndex(ctx)
	assert.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

func TestPostTracker_IsPostDownloaded(t *testing.T) {
	tracker := NewPostTracker("/test", "html")

	// Manually add some posts to the tracker
	tracker.downloadedPosts = map[string]DownloadedPost{
		"test-post-1": {
			FilePath: "/test/20231215_143022_test-post-1.html",
			Slug:     "test-post-1",
			Format:   "html",
		},
		"another-post": {
			FilePath: "/test/20231216_120000_another-post.html",
			Slug:     "another-post",
			Format:   "html",
		},
	}

	tests := []struct {
		name     string
		url      string
		expected bool
	}{
		{
			name:     "existing post",
			url:      "https://example.substack.com/p/test-post-1",
			expected: true,
		},
		{
			name:     "another existing post",
			url:      "https://example.substack.com/p/another-post",
			expected: true,
		},
		{
			name:     "non-existing post",
			url:      "https://example.substack.com/p/non-existing-post",
			expected: false,
		},
		{
			name:     "invalid URL",
			url:      "not-a-valid-url",
			expected: false,
		},
		{
			name:     "URL without /p/ path",
			url:      "https://example.substack.com/about",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tracker.IsPostDownloaded(tt.url)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestPostTracker_GetDownloadedPost(t *testing.T) {
	tracker := NewPostTracker("/test", "html")

	// Add test data
	expectedPost := DownloadedPost{
		FilePath:   "/test/20231215_143022_test-post.html",
		Slug:       "test-post",
		Format:     "html",
		DatePrefix: "20231215_143022",
	}
	tracker.downloadedPosts = map[string]DownloadedPost{
		"test-post": expectedPost,
	}

	t.Run("existing post by URL", func(t *testing.T) {
		post, exists := tracker.GetDownloadedPost("https://example.substack.com/p/test-post")
		assert.True(t, exists)
		assert.Equal(t, expectedPost, post)
	})

	t.Run("existing post by slug", func(t *testing.T) {
		post, exists := tracker.GetDownloadedPostBySlug("test-post")
		assert.True(t, exists)
		assert.Equal(t, expectedPost, post)
	})

	t.Run("non-existing post", func(t *testing.T) {
		post, exists := tracker.GetDownloadedPost("https://example.substack.com/p/non-existing")
		assert.False(t, exists)
		assert.Equal(t, DownloadedPost{}, post)
	})

	t.Run("invalid URL", func(t *testing.T) {
		post, exists := tracker.GetDownloadedPost("invalid-url")
		assert.False(t, exists)
		assert.Equal(t, DownloadedPost{}, post)
	})
}

func TestPostTracker_FilterDiscoveredLinks(t *testing.T) {
	tracker := NewPostTracker("/test", "html")

	// Add some existing posts
	tracker.downloadedPosts = map[string]DownloadedPost{
		"existing-post-1": {Slug: "existing-post-1"},
		"existing-post-2": {Slug: "existing-post-2"},
	}

	// Create test discovered links
	discoveredLinks := []DiscoveredLink{
		{URL: "https://example.substack.com/p/existing-post-1", PostSlug: "existing-post-1"},
		{URL: "https://example.substack.com/p/new-post-1", PostSlug: "new-post-1"},
		{URL: "https://example.substack.com/p/existing-post-2", PostSlug: "existing-post-2"},
		{URL: "https://example.substack.com/p/new-post-2", PostSlug: "new-post-2"},
	}

	newLinks, existingLinks := tracker.FilterDiscoveredLinks(discoveredLinks)

	// Verify results
	assert.Len(t, newLinks, 2)
	assert.Len(t, existingLinks, 2)

	// Check new links
	newSlugs := make([]string, len(newLinks))
	for i, link := range newLinks {
		newSlugs[i] = link.PostSlug
	}
	assert.Contains(t, newSlugs, "new-post-1")
	assert.Contains(t, newSlugs, "new-post-2")

	// Check existing links
	existingSlugs := make([]string, len(existingLinks))
	for i, link := range existingLinks {
		existingSlugs[i] = link.PostSlug
	}
	assert.Contains(t, existingSlugs, "existing-post-1")
	assert.Contains(t, existingSlugs, "existing-post-2")
}

func TestPostTracker_FilterDiscoveredURLs(t *testing.T) {
	tracker := NewPostTracker("/test", "html")

	// Add some existing posts
	tracker.downloadedPosts = map[string]DownloadedPost{
		"existing-post":    {Slug: "existing-post"},
		"another-existing": {Slug: "another-existing"},
	}

	urls := []string{
		"https://example.substack.com/p/existing-post",
		"https://example.substack.com/p/new-post",
		"https://example.substack.com/p/another-existing",
		"https://example.substack.com/p/another-new-post",
		"invalid-url-format",
		"https://example.substack.com/about", // No /p/ path
	}

	newURLs, existingURLs := tracker.FilterDiscoveredURLs(urls)

	// Verify results
	assert.Len(t, existingURLs, 2)
	assert.Len(t, newURLs, 4) // 2 new posts + 2 invalid URLs (safer to include)

	assert.Contains(t, existingURLs, "https://example.substack.com/p/existing-post")
	assert.Contains(t, existingURLs, "https://example.substack.com/p/another-existing")

	assert.Contains(t, newURLs, "https://example.substack.com/p/new-post")
	assert.Contains(t, newURLs, "https://example.substack.com/p/another-new-post")
	assert.Contains(t, newURLs, "invalid-url-format")
	assert.Contains(t, newURLs, "https://example.substack.com/about")
}

func TestPostTracker_GetStats(t *testing.T) {
	tracker := NewPostTracker("/test/output", "html")

	// Initially empty
	stats := tracker.GetStats()
	assert.Equal(t, 0, stats.TotalDownloaded)
	assert.Equal(t, "/test/output", stats.OutputFolder)
	assert.Equal(t, "html", stats.Format)

	// Add some posts
	tracker.downloadedPosts = map[string]DownloadedPost{
		"post-1": {Slug: "post-1"},
		"post-2": {Slug: "post-2"},
		"post-3": {Slug: "post-3"},
	}

	stats = tracker.GetStats()
	assert.Equal(t, 3, stats.TotalDownloaded)
	assert.Equal(t, "/test/output", stats.OutputFolder)
	assert.Equal(t, "html", stats.Format)
}

func TestPostTracker_GetAllDownloadedPosts(t *testing.T) {
	tracker := NewPostTracker("/test", "html")

	// Initially empty
	posts := tracker.GetAllDownloadedPosts()
	assert.Len(t, posts, 0)

	// Add some posts
	expectedPosts := map[string]DownloadedPost{
		"post-1": {FilePath: "/test/post-1.html", Slug: "post-1", Format: "html"},
		"post-2": {FilePath: "/test/post-2.html", Slug: "post-2", Format: "html"},
	}
	tracker.downloadedPosts = expectedPosts

	posts = tracker.GetAllDownloadedPosts()
	assert.Len(t, posts, 2)

	// Verify all posts are returned (order may vary)
	slugs := make([]string, len(posts))
	for i, post := range posts {
		slugs[i] = post.Slug
	}
	assert.Contains(t, slugs, "post-1")
	assert.Contains(t, slugs, "post-2")
}

func TestURLToExpectedPath(t *testing.T) {
	tests := []struct {
		name         string
		url          string
		outputFolder string
		format       string
		expected     string
	}{
		{
			name:         "valid Substack URL",
			url:          "https://example.substack.com/p/test-post",
			outputFolder: "/output",
			format:       "html",
			expected:     "/output/*_test-post.html",
		},
		{
			name:         "URL with parameters",
			url:          "https://example.substack.com/p/test-post?utm_source=test",
			outputFolder: "/output",
			format:       "md",
			expected:     "/output/*_test-post.md",
		},
		{
			name:         "invalid URL",
			url:          "not-a-valid-url",
			outputFolder: "/output",
			format:       "html",
			expected:     "",
		},
		{
			name:         "URL without /p/ path",
			url:          "https://example.substack.com/about",
			outputFolder: "/output",
			format:       "html",
			expected:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := URLToExpectedPath(tt.url, tt.outputFolder, tt.format)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestURLToExpectedFilename(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		format   string
		expected string
	}{
		{
			name:     "valid Substack URL",
			url:      "https://example.substack.com/p/test-post",
			format:   "html",
			expected: "*_test-post.html",
		},
		{
			name:     "URL with parameters",
			url:      "https://example.substack.com/p/test-post?utm_source=test",
			format:   "md",
			expected: "*_test-post.md",
		},
		{
			name:     "invalid URL",
			url:      "not-a-valid-url",
			format:   "html",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := URLToExpectedFilename(tt.url, tt.format)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestPostTracker_Concurrency(t *testing.T) {
	tracker := NewPostTracker("/test", "html")

	// Add initial data
	tracker.downloadedPosts = map[string]DownloadedPost{
		"post-1": {Slug: "post-1"},
		"post-2": {Slug: "post-2"},
	}

	// Test concurrent access
	var wg sync.WaitGroup
	numGoroutines := 10

	// Concurrent reads
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(i int) {
			defer wg.Done()

			// Test various read operations
			_ = tracker.IsPostDownloaded("https://example.substack.com/p/post-1")
			_, _ = tracker.GetDownloadedPost("https://example.substack.com/p/post-2")
			_ = tracker.GetStats()
			_ = tracker.GetAllDownloadedPosts()

			urls := []string{
				"https://example.substack.com/p/post-1",
				fmt.Sprintf("https://example.substack.com/p/new-post-%d", i),
			}
			_, _ = tracker.FilterDiscoveredURLs(urls)
		}(i)
	}

	wg.Wait()

	// Verify data integrity
	stats := tracker.GetStats()
	assert.Equal(t, 2, stats.TotalDownloaded)
}

func TestPostTracker_Integration(t *testing.T) {
	// Create temporary directory with actual files
	tempDir, err := os.MkdirTemp("", "post-tracker-integration-*")
	require.NoError(t, err)
	defer os.RemoveAll(tempDir)

	// Create files that match the expected naming convention
	testFiles := []struct {
		filename string
		content  string
	}{
		{"20231215_143022_integration-test-1.html", "<html>Test 1</html>"},
		{"20231216_120000_integration-test-2.html", "<html>Test 2</html>"},
		{"20231217_090000_another-integration-test.html", "<html>Test 3</html>"},
	}

	for _, file := range testFiles {
		filePath := filepath.Join(tempDir, file.filename)
		err := os.WriteFile(filePath, []byte(file.content), 0644)
		require.NoError(t, err)
	}

	// Create tracker and build index
	tracker := NewPostTracker(tempDir, "html")
	ctx := context.Background()

	err = tracker.BuildIndex(ctx)
	require.NoError(t, err)

	// Test discovered links filtering
	discoveredLinks := []DiscoveredLink{
		{URL: "https://example.substack.com/p/integration-test-1", PostSlug: "integration-test-1"},
		{URL: "https://example.substack.com/p/new-discovered-post", PostSlug: "new-discovered-post"},
		{URL: "https://example.substack.com/p/another-integration-test", PostSlug: "another-integration-test"},
	}

	newLinks, existingLinks := tracker.FilterDiscoveredLinks(discoveredLinks)

	// Verify results
	assert.Len(t, newLinks, 1)
	assert.Len(t, existingLinks, 2)

	assert.Equal(t, "new-discovered-post", newLinks[0].PostSlug)

	existingSlugs := make([]string, len(existingLinks))
	for i, link := range existingLinks {
		existingSlugs[i] = link.PostSlug
	}
	assert.Contains(t, existingSlugs, "integration-test-1")
	assert.Contains(t, existingSlugs, "another-integration-test")

	// Verify stats
	stats := tracker.GetStats()
	assert.Equal(t, 3, stats.TotalDownloaded)
	assert.Equal(t, tempDir, stats.OutputFolder)
	assert.Equal(t, "html", stats.Format)
}

// Benchmark tests
func BenchmarkPostTracker_IsPostDownloaded(b *testing.B) {
	tracker := NewPostTracker("/test", "html")

	// Add 1000 posts
	for i := 0; i < 1000; i++ {
		slug := fmt.Sprintf("post-%d", i)
		tracker.downloadedPosts[slug] = DownloadedPost{Slug: slug}
	}

	url := "https://example.substack.com/p/post-500"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tracker.IsPostDownloaded(url)
	}
}

func BenchmarkPostTracker_FilterDiscoveredURLs(b *testing.B) {
	tracker := NewPostTracker("/test", "html")

	// Add 500 existing posts
	for i := 0; i < 500; i++ {
		slug := fmt.Sprintf("existing-post-%d", i)
		tracker.downloadedPosts[slug] = DownloadedPost{Slug: slug}
	}

	// Create test URLs (mix of existing and new)
	urls := make([]string, 100)
	for i := 0; i < 100; i++ {
		if i%2 == 0 {
			urls[i] = fmt.Sprintf("https://example.substack.com/p/existing-post-%d", i/2)
		} else {
			urls[i] = fmt.Sprintf("https://example.substack.com/p/new-post-%d", i)
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tracker.FilterDiscoveredURLs(urls)
	}
}
