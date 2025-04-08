//go:build !solution

package main

// Не уверен в "хорошести" решения, многое я заифал, многое мне просто не нравится, как выглядит. Буду рад комментариям на ревью!

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var repository string
var revision string
var orderBy string
var useCommitter bool
var format string
var extensions string
var languages string
var exclude string
var restrictTo string

var rootCmd = &cobra.Command{
	Use:   "gitfame",
	Short: "Gitfame is a CLI tool for collecting stats about authors in a Git repository",

	Run: func(cmd *cobra.Command, args []string) {
		cmdGit := exec.Command("git", "rev-parse", "--is-inside-work-tree")
		cmdGit.Dir = repository
		cmdGit.Stderr = os.Stderr
		_, err := cmdGit.Output()
		if err != nil {
			fmt.Fprintf(os.Stderr, "no git: %v\n", err)
			os.Exit(1)
		}

		_, cur, _, _ := runtime.Caller(0)
		home := filepath.Join(filepath.Dir(cur), "..", "..", "..")
		root, _ := os.Getwd()
		whiteListExts := make(map[string]struct{}, 0)
		whiteListFilesTemplates := make(map[string]struct{}, 0)
		blackListFilesTemplates := make(map[string]struct{}, 0)

		fmt.Fprintln(os.Stderr, "Loading flags and languages...")
		if repository != "" {
			root = repository
		}
		if extensions != "" {
			extList := strings.Split(extensions, ",")
			for _, ext := range extList {
				whiteListExts[ext] = struct{}{}
			}
		}
		if languages != "" {
			var langMapping []LanguageInfo
			langMapping, err = loadLanguages(home)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error loading language configuration: %v\n", err)
				os.Exit(1)
			}
			namesMap := makeNamesMap(langMapping)

			langList := strings.Split(languages, ",")
			for _, language := range langList {
				language = strings.ToLower(language)
				if extList, ok := namesMap[language]; !ok {
					fmt.Fprintf(os.Stderr, "Language '%s' is absent\n", language)
				} else {
					for _, ext := range extList.Exts {
						whiteListExts[ext] = struct{}{}
					}
				}
			}
		}
		if exclude != "" {
			excludeList := strings.Split(exclude, ",")
			for _, exclude := range excludeList {
				blackListFilesTemplates[exclude] = struct{}{}
			}
		}
		if restrictTo != "" {
			restrictToList := strings.Split(restrictTo, ",")
			for _, exclude := range restrictToList {
				whiteListFilesTemplates[exclude] = struct{}{}
			}
		}

		fmt.Fprintln(os.Stderr, "Getting list of files...")
		files, err := getGitFiles(repository, revision)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting file list: %v\n", err)
			os.Exit(1)
		}

		fmt.Fprintln(os.Stderr, "Filtering files...")
		filteredFiles := filterFiles(files, whiteListExts, whiteListFilesTemplates, blackListFilesTemplates)

		fmt.Fprintln(os.Stderr, "Processing files with git blame...")
		globalStats := make(statsMap)
		superMagickMap := make(map[pair]string)
		commitNormalForm := exec.Command("git", "rev-parse", revision+"^{commit}")
		commitNormalForm.Dir = root
		rev, _ := commitNormalForm.Output()

		for _, file := range filteredFiles {
			fileStats := make(statsMap)
			err := processFile(root, string(rev)[0:40], file, useCommitter, fileStats, superMagickMap)
			if err != nil {
				fmt.Printf("Error processing file %s: %v\n", file, err)
				return
			}
			mergeStats(globalStats, fileStats)
		}

		fmt.Fprintln(os.Stderr, "Sorting results...")
		var finalResults []*AuthorStats
		for _, s := range globalStats {
			finalResults = append(finalResults, s)
		}
		sortStats(finalResults, orderBy)

		out(finalResults)
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&repository, "repository", ".", "Path to the Git repository (default: current directory)")
	rootCmd.PersistentFlags().StringVar(&revision, "revision", "HEAD", "Git revision (default: HEAD)")
	rootCmd.PersistentFlags().StringVar(&orderBy, "order-by", "lines", "Sort key: lines, commits, or files")
	rootCmd.PersistentFlags().BoolVar(&useCommitter, "use-committer", false, "Use committer instead of author (default: author)")
	rootCmd.PersistentFlags().StringVar(&format, "format", "tabular", "Output format: tabular, csv, json, or json-lines")
	rootCmd.PersistentFlags().StringVar(&extensions, "extensions", "", "Comma-separated list of file extensions to include (e.g., '.go,.md')")
	rootCmd.PersistentFlags().StringVar(&languages, "languages", "", "Comma-separated list of languages (e.g., 'go,markdown')")
	rootCmd.PersistentFlags().StringVar(&exclude, "exclude", "", "Comma-separated list of glob patterns to exclude files")
	rootCmd.PersistentFlags().StringVar(&restrictTo, "restrict-to", "", "Comma-separated list of glob patterns to restrict file inclusion")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
