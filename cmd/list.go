package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
)

// listCmd represents the list command
var (
	pubUrl  string
	listCmd = &cobra.Command{
		Use:   "list",
		Short: "List the posts of a Substack",
		Long:  `List the posts of a Substack`,
		Run: func(cmd *cobra.Command, args []string) {
			parsedURL, err := parseURL(pubUrl)
			if err != nil {
				log.Fatal(err)
			}
			mainWebsite := fmt.Sprintf("%s://%s", parsedURL.Scheme, parsedURL.Host)
			if verbose {
				fmt.Printf("Main website: %s\n", mainWebsite)
				fmt.Println("Getting all posts URLs...")
			}
			dateFilterfunc := makeDateFilterFunc(beforeDate, afterDate)
			urls, err := extractor.GetAllPostsURLs(ctx, mainWebsite, dateFilterfunc, count)
			if err != nil {
				log.Fatal(err)
			}
			if verbose {
				fmt.Printf("Found %d posts.\n", len(urls))
			}
			for i, url := range urls {
				if verbose {
					fmt.Printf("Post %d: %s\n", i+1, url)
				} else {
					fmt.Println(url)
				}
			}
		},
	}
)

func init() {
	listCmd.Flags().StringVarP(&pubUrl, "url", "u", "", "Specify the Substack url")
	listCmd.MarkFlagRequired("url")
}
