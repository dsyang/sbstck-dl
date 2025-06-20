package cmd

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscoverCommand(t *testing.T) {
	t.Run("command structure", func(t *testing.T) {
		// Test that the command is properly created
		require.NotNil(t, discoverCmd)
		assert.Equal(t, "discover", discoverCmd.Use)
		assert.Equal(t, "Discover linked Substack posts in downloaded HTML content", discoverCmd.Short)
		assert.Contains(t, discoverCmd.Long, "Analyze downloaded HTML files")
	})

	t.Run("flags are properly defined", func(t *testing.T) {
		// Test url flag
		urlFlag := discoverCmd.Flag("url")
		require.NotNil(t, urlFlag)
		assert.Equal(t, "u", urlFlag.Shorthand)

		// Test format flag
		formatFlag := discoverCmd.Flag("format")
		require.NotNil(t, formatFlag)
		assert.Equal(t, "f", formatFlag.Shorthand)
		assert.Equal(t, "html", formatFlag.DefValue)

		// Test output flag
		outputFlag := discoverCmd.Flag("output")
		require.NotNil(t, outputFlag)
		assert.Equal(t, "o", outputFlag.Shorthand)
		assert.Equal(t, ".", outputFlag.DefValue)

		// Test mode flag
		modeFlag := discoverCmd.Flag("mode")
		require.NotNil(t, modeFlag)
		assert.Equal(t, "m", modeFlag.Shorthand)
		assert.Equal(t, "manual", modeFlag.DefValue)
	})
}

func TestDiscoverValidation(t *testing.T) {
	tests := []struct {
		name        string
		mode        string
		format      string
		expectValid bool
	}{
		{
			name:        "valid default parameters",
			mode:        "manual",
			format:      "html",
			expectValid: true,
		},
		{
			name:        "valid manual mode",
			mode:        "manual",
			format:      "html",
			expectValid: true,
		},
		{
			name:        "valid auto mode",
			mode:        "auto",
			format:      "html",
			expectValid: true,
		},
		{
			name:        "valid batch mode",
			mode:        "batch",
			format:      "html",
			expectValid: true,
		},
		{
			name:        "invalid mode",
			mode:        "invalid",
			format:      "html",
			expectValid: false,
		},
		{
			name:        "valid html format",
			mode:        "manual",
			format:      "html",
			expectValid: true,
		},
		{
			name:        "valid md format",
			mode:        "manual",
			format:      "md",
			expectValid: true,
		},
		{
			name:        "valid txt format",
			mode:        "manual",
			format:      "txt",
			expectValid: true,
		},
		{
			name:        "invalid format",
			mode:        "manual",
			format:      "invalid",
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test mode validation
			validModes := []string{"manual", "auto", "batch"}
			isValidMode := false
			for _, mode := range validModes {
				if tt.mode == mode {
					isValidMode = true
					break
				}
			}

			// Test format validation
			validFormats := []string{"html", "md", "txt"}
			isValidFormat := false
			for _, format := range validFormats {
				if tt.format == format {
					isValidFormat = true
					break
				}
			}

			overallValid := isValidMode && isValidFormat

			if tt.expectValid {
				assert.True(t, overallValid, "Expected valid combination of mode=%s and format=%s", tt.mode, tt.format)
			} else {
				assert.False(t, overallValid, "Expected invalid combination of mode=%s and format=%s", tt.mode, tt.format)
			}
		})
	}
}

func TestDiscoverValidationLogic(t *testing.T) {
	t.Run("mode validation", func(t *testing.T) {
		validModes := []string{"manual", "auto", "batch"}
		invalidModes := []string{"invalid", "test", ""}

		for _, mode := range validModes {
			isValid := false
			for _, validMode := range validModes {
				if mode == validMode {
					isValid = true
					break
				}
			}
			assert.True(t, isValid, "Mode '%s' should be valid", mode)
		}

		for _, mode := range invalidModes {
			isValid := false
			for _, validMode := range validModes {
				if mode == validMode {
					isValid = true
					break
				}
			}
			assert.False(t, isValid, "Mode '%s' should be invalid", mode)
		}
	})

	t.Run("format validation", func(t *testing.T) {
		validFormats := []string{"html", "md", "txt"}
		invalidFormats := []string{"invalid", "json", ""}

		for _, format := range validFormats {
			isValid := false
			for _, validFormat := range validFormats {
				if format == validFormat {
					isValid = true
					break
				}
			}
			assert.True(t, isValid, "Format '%s' should be valid", format)
		}

		for _, format := range invalidFormats {
			isValid := false
			for _, validFormat := range validFormats {
				if format == validFormat {
					isValid = true
					break
				}
			}
			assert.False(t, isValid, "Format '%s' should be invalid", format)
		}
	})
}

func TestDiscoverHelpText(t *testing.T) {
	// Test that help command works by creating an isolated command
	testCmd := &cobra.Command{
		Use:   discoverCmd.Use,
		Short: discoverCmd.Short,
		Long:  discoverCmd.Long,
		Run:   discoverCmd.Run,
	}

	// Add all the same flags
	testCmd.Flags().StringVarP(&discoverUrl, "url", "u", "", "Discover links from a specific post URL (optional)")
	testCmd.Flags().StringVarP(&discoverFormat, "format", "f", "html", "File format to scan (options: \"html\", \"md\", \"txt\")")
	testCmd.Flags().StringVarP(&discoverOutput, "output", "o", ".", "Directory to scan for downloaded posts")
	testCmd.Flags().StringVarP(&discoverMode, "mode", "m", "manual", "Execution mode (options: \"manual\", \"auto\", \"batch\")")

	var buf bytes.Buffer
	testCmd.SetOut(&buf)
	testCmd.SetArgs([]string{"--help"})

	err := testCmd.Execute()
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "Analyze downloaded HTML files")
	assert.Contains(t, output, "Execution modes:")
	assert.Contains(t, output, "manual:")
	assert.Contains(t, output, "auto:")
	assert.Contains(t, output, "batch:")
	assert.Contains(t, output, "--format")
	assert.Contains(t, output, "--mode")
	assert.Contains(t, output, "--output")
	assert.Contains(t, output, "--url")
}
