# Convert Post-Process Command Implementation Plan

## Overview
Create a `convert` sub-command under the `post-process` command that reads HTML files from a folder and converts them to other formats (markdown, text, or HTML with different formatting) using the existing conversion functionality from the `lib.Post` struct.

## Command Specifications
- **Command name**: `post-process convert`
- **Required flags** (inherited from parent):
  - `--url, -u`: The Substack URL to match against (for consistent file naming patterns)
  - `--folder, -f`: Folder containing HTML files to convert
- **Optional flags** (inherited from parent):
  - `--file`: Specific file in folder to convert (if not provided, process all HTML files)
  - `--dry-run, -d`: Show what would be converted without actually converting
  - `--count, -n`: Limit number of files to process (inherited from root)
- **Convert-specific flags**:
  - `--format`: Target format for conversion ("html", "md", "txt", default: "md")
  - `--output-dir`: Output directory for converted files (default: current folder)
  - `--with-title`: Include title in converted content (default: true)

## Implementation Steps

- [ ] 1.0 Command Structure Setup
  - [ ] 1.1 Create `cmd/post_process_convert.go` file following the existing pattern from `post_process_find_links.go` and `post_process_offline.go`
  - [ ] 1.2 Define convert-specific command flags and validation
  - [ ] 1.3 Add command to `postProcessCmd` in `cmd/post_process.go`
  - [ ] 1.4 Implement basic command structure with cobra following existing patterns

- [ ] 2.0 HTML to Post Conversion Logic
  - [ ] 2.1 Leverage existing `OfflineProcessor.ConvertHTMLFileToPost` method from `lib/offline_processor.go`

- [ ] 3.0 File Processing and Discovery
  - [ ] 3.1 Reuse existing HTML file discovery logic from `offline_processor.go`
  - [ ] 3.2 Add function to validate and filter HTML files in the specified folder
  - [ ] 3.3 Implement file filtering based on the `--file` parameter
  - [ ] 3.4 Add support for `--count` limit following existing patterns
  - [ ] 3.5 Include functionality to skip files that have already been processed

- [ ] 4.0 Format Conversion Logic
  - [ ] 4.1 Utilize existing `Post.WriteToFile` method for format conversion
  - [ ] 4.2 Use existing format conversion methods:
    - `Post.ToHTML(withTitle)` for HTML output
    - `Post.ToMD(withTitle)` for Markdown output
    - `Post.ToText(withTitle)` for text output
  - [ ] 4.3 Implement output file naming convention: `{original_name}_converted.{format}`
  - [ ] 4.4 Add validation for supported output formats

- [ ] 5.0 Output Directory Management
  - [ ] 5.1 no need

- [ ] 6.0 Progress Reporting and Verbose Output
  - [ ] 6.1 Add progress bar for batch conversions following `offline_processor.go` pattern
  - [ ] 6.2 Implement verbose output showing:
    - Files being processed
    - Conversion format and destination
    - Success/failure statistics
  - [ ] 6.3 Add dry-run mode showing what would be converted
  - [ ] 6.4 Include timing information following existing command patterns

- [ ] 7.0 Error Handling and Validation
  - [ ] 7.1 Validate input folder exists and contains HTML files
  - [ ] 7.2 Validate output directory is writable
  - [ ] 7.3 Handle conversion errors gracefully (skip failed files, continue processing)
  - [ ] 7.4 Provide clear error messages for common issues

- [ ] 8.0 Integration and Testing
  - [ ] 8.1 Add unit tests following existing test patterns in `lib/*_test.go`
  - [ ] 8.2 Test with various HTML file structures and edge cases
  - [ ] 8.3 Test all supported output formats
  - [ ] 8.4 Add integration tests for the command interface
  - [ ] 8.5 Follow Go testing conventions from existing codebase

## Technical Implementation Details

### Dependencies
- Reuse existing `lib.Post` struct and its conversion methods
- Leverage `OfflineProcessor.ConvertHTMLFileToPost` for HTML parsing
- Use existing cobra command patterns and flag handling
- Utilize existing progress bar and verbose output utilities

### File Structure
```
cmd/
  post_process_convert.go     # New convert command implementation
  post_process.go            # Updated to include convert command
lib/
  (potentially add convert-specific utilities if needed)
```

### Core Conversion Flow
1. Discover HTML files in source folder (specific file or all files)
2. For each HTML file:
   - Convert HTML file to `lib.Post` object using existing logic
   - Use `Post.WriteToFile(outputPath, targetFormat)` for conversion
   - Handle errors and continue processing remaining files
3. Report conversion statistics and timing

### Command Usage Examples
```bash
# Convert all HTML files in folder to Markdown
sbstck-dl post-process convert --url https://example.substack.com --folder ./html-files --format md

# Convert specific file to text format
sbstck-dl post-process convert --url https://example.substack.com --folder ./html-files --file article.html --format txt

# Convert with custom output directory
sbstck-dl post-process convert --url https://example.substack.com --folder ./html-files --format md --output-dir ./converted

# Dry run to see what would be converted
sbstck-dl post-process convert --url https://example.substack.com --folder ./html-files --format md --dry-run

# Convert latest 5 files only
sbstck-dl post-process convert --url https://example.substack.com --folder ./html-files --format md --count 5
```

### Output File Naming Convention
- Pattern: `{original_basename}_converted.{target_format}`
- Examples:
  - `20231215_142030_my-post.html` → `20231215_142030_my-post_converted.md`
  - `article.html` → `article_converted.txt`

## Success Criteria
- Command processes HTML files correctly using existing conversion logic
- Supports all existing formats (html, md, txt) with consistent output quality
- Follows existing codebase patterns and conventions
- Includes comprehensive error handling and user feedback
- Provides clear progress reporting and verbose output options
- Includes appropriate unit and integration tests
- Maintains consistent CLI interface with other post-process commands
- Handles edge cases gracefully (malformed HTML, permission issues, etc.)

## Code Quality Requirements
- Follow modern Go conventions and existing codebase style
- Maintain consistency with existing post-process command patterns
- Include comprehensive tests for all major functionality
- Use existing utilities and avoid code duplication
- Provide clear documentation and inline comments
- Handle errors gracefully with informative messages