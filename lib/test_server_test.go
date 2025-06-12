package lib

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

// Helper function to create a sample Post for testing
func createSamplePost() Post {
	return Post{
		Id:               123,
		PublicationId:    456,
		Type:             "post",
		Slug:             "test-post",
		PostDate:         "2023-01-01",
		CanonicalUrl:     "https://example.substack.com/p/test-post",
		PreviousPostSlug: "previous-post",
		NextPostSlug:     "next-post",
		CoverImage:       "https://example.com/image.jpg",
		Description:      "Test description",
		WordCount:        100,
		Title:            "Test Post",
		BodyHTML:         "<p>This is a <strong>test</strong> post.</p>",
	}
}

// Helper function to create a mock HTML page with embedded JSON
func createMockSubstackHTML(post Post) string {
	// Create a wrapper and marshal it to JSON
	wrapper := PostWrapper{Post: post}
	jsonBytes, _ := json.Marshal(wrapper)

	// Escape quotes for embedding in JavaScript
	escapedJSON := strings.ReplaceAll(string(jsonBytes), `"`, `\"`)

	return fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
  <title>%s</title>
</head>
<body>
  <div class="post">Some content</div>
  <script>
    window._preloads = JSON.parse("%s")
  </script>
</body>
</html>
`, post.Title, escapedJSON)
}

// createSubstackTestServer creates a test server that serves mock Substack pages
func createSubstackTestServer() (*httptest.Server, map[string]Post) {
	posts := make(map[string]Post)

	// Create several sample posts
	for i := 1; i <= 5; i++ {
		post := createSamplePost()
		post.Id = i
		post.Title = fmt.Sprintf("Test Post %d", i)
		post.Slug = fmt.Sprintf("test-post-%d", i)
		post.CanonicalUrl = fmt.Sprintf("https://example.substack.com/p/test-post-%d", i)

		posts[fmt.Sprintf("/p/test-post-%d", i)] = post
	}

	// Create sitemap XML
	sitemapXML := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
`
	for _, post := range posts {
		sitemapXML += fmt.Sprintf(`  <url>
    <loc>https://example.substack.com/p/%s</loc>
    <lastmod>%s</lastmod>
  </url>
`, post.Slug, post.PostDate)
	}
	sitemapXML += `</urlset>`

	// Create server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// Handle sitemap request
		if path == "/sitemap.xml" {
			w.Header().Set("Content-Type", "application/xml")
			w.Write([]byte(sitemapXML))
			return
		}

		// Handle post requests
		post, exists := posts[path]
		if exists {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(createMockSubstackHTML(post)))
			return
		}

		if strings.HasSuffix(r.URL.Path, ".jpg") {
			w.Header().Set("Content-Type", "image/jpeg")
			w.Write([]byte("fake-image-data"))
			return
		}

		// Handle not found
		w.WriteHeader(http.StatusNotFound)
	}))

	return server, posts
}
