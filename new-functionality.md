# Plan: Substack Post Downloader with Image Localization

## Overview
This functionality will allow users to download a Substack post along with all its images and create a fully offline-readable version with localized image references.

## Output Structure
```
<post-name>/
  ├── original.html    # Original downloaded HTML
  ├── index.html       # Modified HTML with local image references
  └── images/         # Directory containing downloaded images
      ├── image1.jpg
      ├── image2.png
      └── ...
```

## Implementation Steps

1. URL Processing and Initial Download
    1.1 Add function to validate and process Substack URLs
    1.2 Implement HTML content download using the existing Fetcher
    1.3 Extract post title/slug for folder naming
    1.4 Save original HTML content

2. HTML Parsing and Image Discovery
    2.1 Parse HTML content using goquery
    2.2 Identify all image elements and their sources
    2.3 Create a mapping of original URLs to future local paths
    2.4 Handle both regular `<img>` tags and background images in CSS (if present)

3. Image Download System
    3.1 Create function to download images using Fetcher with proper error handling
    3.2 Implement retry mechanism for failed downloads (reuse Fetcher logic)
    3.3 Generate unique filenames for downloaded images
    3.4 Preserve original file extensions
    3.5 Handle various image formats (jpg, png, webp, etc.)

4. Directory Structure Creation
    4.1 Create main post directory using sanitized post name
    4.2 Create images subdirectory
    4.3 Implement collision handling for existing directories
    4.4 Set up proper permissions

5. HTML Modification
    5.1 Create function to rewrite image references using goquery
    5.2 Update `src` attributes in `<img>` tags
    5.3 Update CSS background-image URLs (if present)
    5.4 Preserve all other HTML content and structure
    5.5 Handle relative vs absolute URLs

6. File Management
    6.1 Save original HTML as `original.html`
    6.2 Save modified HTML as `index.html`
    6.3 Implement proper error handling for file operations
    6.4 Add cleanup in case of failures

7. Progress Reporting
    7.1 Add progress indicators for long-running operations (reuse progressbar)
    7.2 Report number of images found/downloaded
    7.3 Show final status and location of saved content

## Technical Considerations

### Dependencies (Go)
- HTML parsing library: github.com/PuerkitoBio/goquery
- HTTP client and rate limiting: net/http, golang.org/x/time/rate (via Fetcher)
- Progress bar: github.com/schollz/progressbar/v3
- URL parsing: net/url
- File system operations: os, path/filepath

### Error Handling
- Network failures during downloads
- Invalid HTML content
- Missing images
- File system permissions
- Duplicate filenames
- Invalid characters in filenames

### Performance
- Parallel image downloads for faster processing (Fetcher supports concurrency)
- Efficient HTML parsing
- Proper memory management for large posts

### Security
- Sanitize filenames and paths
- Validate image content types
- Handle redirects safely
- Respect robots.txt

## Future Enhancements
- Support for multiple posts download
- Custom output directory structure
- Image optimization options
- CSS and JS asset localization
- Configurable retry policies
- Cache for repeated downloads