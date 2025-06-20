## Relevant Files

- `cmd/discover.go` - ✅ New CLI command for linked post discovery functionality
- `cmd/discover_test.go` - ✅ Unit tests for the discover command
- `lib/link_extractor.go` - ✅ Core logic for extracting Substack links from HTML content
- `lib/link_extractor_test.go` - ✅ Unit tests for link extraction functionality
- `lib/post_tracker.go` - ✅ Logic for tracking downloaded posts and detecting duplicates
- `lib/post_tracker_test.go` - ✅ Unit tests for post tracking functionality
- `cmd/download.go` - ✅ Modify to support optional automatic link discovery integration
- `lib/utils.go` - Extend existing utilities if needed for URL parsing and file operations

### Notes

- Unit tests should be placed alongside the code files they are testing
- The discovery command should reuse existing CLI parameters (--output, --format) from download.go
- Integration with existing `lib.FilterExistingPosts` function for duplicate detection
- Use `go test ./...` to run all tests

## Tasks

- [x] 1.0 Create CLI Command Structure for Link Discovery
  - [x] 1.1 Create `cmd/discover.go` with basic cobra command structure
  - [x] 1.2 Add CLI flags that reuse existing patterns: `--output`, `--format`, `--url` (for single post discovery)
  - [x] 1.3 Add new flags for discovery modes: `--mode` (manual, auto, batch)
  - [x] 1.4 Register the discover command in `cmd/root.go`
  - [x] 1.5 Implement command validation and help text
  - [x] 1.6 Add basic command structure tests in `cmd/discover_test.go`

- [x] 2.0 Implement HTML Content Parsing and Link Extraction
  - [x] 2.1 Create `lib/link_extractor.go` with HTML parsing functionality
  - [x] 2.2 Implement function to scan directory for HTML files (matching existing naming convention)
  - [x] 2.3 Add HTML parsing logic using Go's `golang.org/x/net/html` package
  - [x] 2.4 Implement Substack URL pattern matching (`https://[author].substack.com/p/[post]`)
  - [x] 2.5 Add URL extraction and validation functions
  - [x] 2.6 Implement error handling for malformed HTML and broken links
  - [x] 2.7 Add concurrent processing for multiple HTML files
  - [x] 2.8 Create comprehensive unit tests in `lib/link_extractor_test.go`

- [x] 3.0 Implement Duplicate Detection and Post Tracking
  - [x] 3.1 Create `lib/post_tracker.go` for tracking downloaded posts
  - [x] 3.2 Implement function to build index of existing downloaded posts using file system
  - [x] 3.3 Integrate with existing `lib.FilterExistingPosts` logic and `makePath` function
  - [x] 3.4 Add URL-to-filename mapping logic to match existing naming convention
  - [x] 3.5 Implement duplicate detection that compares discovered URLs against existing files
  - [x] 3.6 Add unit tests in `lib/post_tracker_test.go`

- [x] 4.0 Create Output Formatting and Logging System
  - [x] 4.1 Implement stdout output formatter showing discovered links
  - [x] 4.2 Add count display for total discovered vs. already downloaded posts
  - [x] 4.3 Create structured output showing source post -> discovered links mapping
  - [x] 4.4 Add progress indication for large HTML file processing
  - [x] 4.5 Implement verbose output mode integration (using existing `verbose` flag)
  - [x] 4.6 Add summary statistics (total links found, duplicates filtered, new posts available)

- [x] 5.0 Integrate Configurable Execution Modes
  - [x] 5.1 Implement manual execution mode (standalone `discover` command)
  - [x] 5.2 Add automatic execution integration in `cmd/download.go` (post-download hook)
  - [x] 5.3 Implement batch execution mode for processing entire output directories
  - [x] 5.4 Add configuration flag handling for execution modes
  - [x] 5.5 Create integration tests for different execution modes
  - [x] 5.6 Update existing download command to optionally trigger discovery