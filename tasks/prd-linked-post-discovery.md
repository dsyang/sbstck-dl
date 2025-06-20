# Product Requirements Document: Linked Post Discovery

## Introduction/Overview

The Linked Post Discovery feature is a post-processing step that analyzes downloaded Substack HTML content to identify referenced posts that have not yet been downloaded. This feature addresses the current limitation where the downloader misses valuable content that's referenced within posts, ensuring users can build a more complete archive of interconnected Substack content.

The primary goal is to maximize content completeness by automatically discovering and cataloging linked posts, providing users with a comprehensive view of all referenced content for potential download.

## Goals

1. **Content Completeness**: Identify all Substack post links within downloaded HTML content to ensure no valuable referenced content is missed
2. **Intelligent Discovery**: Parse HTML content to extract only direct Substack post URLs using the provided URL parameters
3. **Duplicate Prevention**: Avoid flagging posts that have already been downloaded by checking against existing directory structure
4. **User Control**: Provide configurable options for when and how the discovery process runs
5. **Depth Management**: Limit link discovery to one level deep to prevent infinite crawling

## User Stories

- **As a content curator**, I want to discover all posts referenced in my downloaded content so that I can ensure my archive is complete
- **As a researcher**, I want to see what additional posts are linked from my downloaded content so that I can decide what else to download
- **As a user**, I want control over when the link discovery runs so that I can optimize my workflow
- **As a user**, I want to avoid re-downloading content I already have so that I don't waste time and storage
- **As a user**, I want the system to stop at one level of link following so that it doesn't spiral into downloading entire networks

## Functional Requirements

1. **HTML Content Analysis**: The system must parse all downloaded HTML files in the specified directory to extract Substack post links
2. **URL Pattern Recognition**: The system must identify only direct Substack post links following the pattern `https://[author].substack.com/p/[post]` using provided URL parameters
3. **Duplicate Detection**: The system must check against existing downloaded posts in the directory structure to avoid flagging already-downloaded content
4. **Discovery Logging**: The system must log all discovered linked posts for user review without automatically downloading them
5. **Configurable Execution**: The system must provide multiple execution options:
   - Automatic execution after each post download
   - Manual execution as a separate command/mode
   - Batch execution after all initial downloads complete
6. **Depth Limitation**: The system must limit link discovery to exactly one level deep (do not follow links found in linked posts)
7. **Output Format**: The system must provide a clear, structured output showing discovered links and their source posts
8. **Error Handling**: The system must gracefully handle malformed HTML, broken links, and inaccessible content

## Non-Goals (Out of Scope)

- **Automatic Downloading**: The system will NOT automatically download discovered posts
- **Multi-level Link Following**: The system will NOT follow links beyond the first level (depth > 1)
- **Non-Substack Links**: The system will NOT process links to external sites or non-Substack content
- **Link Validation**: The system will NOT verify that discovered links are currently accessible
- **Content Preview**: The system will NOT provide previews or metadata about discovered posts
- **Cross-Author Discovery**: The system will NOT specifically seek out links to other authors (though it will process them if found)

## Design Considerations

- **Integration Point**: Should integrate with existing CLI command structure
- **Configuration**: May require new command-line flags or configuration options for execution modes
- **Output Format**: Consider structured output (JSON, CSV) alongside human-readable format for programmatic use
- **Progress Indication**: For large archives, provide progress indicators during processing

## Technical Considerations

- **HTML Parsing**: Should use robust HTML parsing library to handle various HTML structures
- **File System Integration**: Must work with existing directory structure and naming conventions
- **URL Parsing**: Should properly handle URL encoding and parameter extraction
- **Performance**: Should efficiently process large numbers of HTML files
- **Memory Management**: Should handle large HTML files without excessive memory usage
- **Concurrent Processing**: Consider parallel processing of multiple HTML files for performance

## Success Metrics

- **Discovery Accuracy**: 95%+ of manual spot-checks confirm discovered links are valid Substack post URLs
- **Duplicate Prevention**: 100% accuracy in identifying already-downloaded posts
- **Performance**: Process 100 HTML files in under 30 seconds on average hardware
- **User Satisfaction**: Users report improved content completeness in their archives

## Open Questions

1. **Output Storage**: Should discovered links be stored in a persistent file/database for future reference?
2. **Link Prioritization**: Should the system provide any indication of link relevance or importance?
3. **Batch Size**: For very large archives, should there be options to process in batches?
4. **Integration Testing**: How should this feature integrate with existing test suites?
5. **Configuration Location**: Should execution mode preferences be stored in a config file or always specified via command line?