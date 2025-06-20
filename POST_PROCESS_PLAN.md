# Post-Process Command Implementation Plan

## Overview
Create a `post-process` command that reads HTML files and extracts links to other Substack posts for a specified Substack URL.

## Command Specifications
- **Command name**: `post-process`
- **Required flags**:
  - `--url, -u`: The Substack URL to match against (similar to download command)
  - `--folder, -f`: Folder containing HTML files to process
- **Optional flags**:
  - `--file`: Specific file in folder to process (if not provided, process all HTML files)
  - `--dry-run, -d`: Print what would be processed without actual processing
- Also support the global `count` flag that is specified by the root command.

## Implementation Steps

### 1. Command Structure Setup
1.1 Create `cmd/post_process.go` file following the existing command patterns
1.2 Define command flags and validation
1.3 Add command to root.go
1.4 Implement basic command structure with cobra

### 2. URL Processing and Validation
2.1 Add function to parse and validate the provided Substack URL
2.2 Extract the base domain from the URL for matching
2.3 Create URL matching logic to identify related Substack posts

### 3. File Processing Logic
3.1 Add function to scan folder for HTML files (if --file not specified)
3.2 Add function to read and validate specific file (if --file specified)
3.3 Implement HTML parsing using existing goquery patterns from the codebase
3.4 Add error handling for file operations

### 4. Link Extraction Logic
4.1 Parse HTML content to find all `<a>` tags
4.2 Extract href attributes from links
4.3 Filter links that match the specified Substack domain/URL pattern
4.4 Validate that links are actually Substack post URLs (contain "/p/")

### 5. Output and Reporting
5.1 Format and print found links with context (filename, link URL)
5.2 Add summary statistics (files processed, links found)
5.3 Handle verbose output similar to other commands
5.4 Implement dry-run mode to show what would be processed

### 6. Integration and Testing
6.1 Add command to root command registration
6.2 Test with various HTML file structures
6.3 Test edge cases (no links found, invalid files, etc.)
6.4 Follow Go testing patterns from existing codebase

## Technical Details

### Dependencies
- Use existing goquery for HTML parsing (already imported in other commands)
- Use existing cobra command patterns
- Leverage existing URL parsing utilities

### File Structure
```
cmd/
  post_process.go          # Main command implementation
lib/
  (potentially add utility functions if needed)
```

### Command Usage Examples
```bash
# Process all HTML files in folder
sbstck-dl post-process --url https://example.substack.com --folder ./downloaded

# Process specific file
sbstck-dl post-process --url https://example.substack.com --folder ./downloaded --file article.html

# Dry run to see what would be processed
sbstck-dl post-process --url https://example.substack.com --folder ./downloaded --dry-run
```

## Success Criteria
- Command processes HTML files correctly
- Accurately identifies and extracts Substack post links
- Provides clear output and error handling
- Follows existing codebase patterns and conventions
- Includes appropriate tests