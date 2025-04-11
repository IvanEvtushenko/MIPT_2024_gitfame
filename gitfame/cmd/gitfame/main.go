//go:build !solution

package main

// Не уверен в "хорошести" решения, многое я заифал, многое мне просто не нравится, как выглядит. Буду рад комментариям на ревью!
// UPD: Нравится уже больше, но в решении не уверен

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"gitlab.com/slon/shad-go/gitfame/internal/filesparser"
	"gitlab.com/slon/shad-go/gitfame/internal/output"
	"gitlab.com/slon/shad-go/gitfame/internal/repositoryparser"
)

var (
	// Внешние переменные, отвечающие за флаги
	repository   string
	revision     string
	orderBy      string
	useCommitter bool
	format       string
	extensions   string
	languages    string
	exclude      string
	restrictTo   string
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "gitfame",
	Short: "Gitfame is a CLI tool for collecting stats about authors in a Git repository",

	RunE: func(cmd *cobra.Command, args []string) error {
		_, curDir, _, _ := runtime.Caller(0)
		home := filepath.Join(filepath.Dir(curDir), "..", "..", "..")
		var whiteListExts map[string]struct{}
		whiteListFilesTemplates := make(map[string]struct{}, 0)
		blackListFilesTemplates := make(map[string]struct{}, 0)

		var err error

		fmt.Fprintln(os.Stderr, "Loading flags and languages...")
		root := ""
		if repository != "" {
			root = repository
		} else {
			root, err = os.Getwd()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return err
			}
		}

		whiteListExts, err = repositoryparser.Parse(home, languages)
		if err != nil {
			return err
		}

		if extensions != "" {
			extList := strings.Split(extensions, ",")
			for _, ext := range extList {
				whiteListExts[ext] = struct{}{}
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
		files, err := repositoryparser.GetGitFiles(repository, revision)
		if err != nil {
			return err
		}

		fmt.Fprintln(os.Stderr, "Filtering files...")
		var filteredFiles []string
		filteredFiles, err = repositoryparser.FilterFiles(files, whiteListExts, whiteListFilesTemplates, blackListFilesTemplates)
		if err != nil {
			return err
		}

		fmt.Fprintln(os.Stderr, "Processing files with git blame...")
		var finalResults []*filesparser.AuthorStats
		finalResults, err = filesparser.Parse(filteredFiles, root, revision, useCommitter, orderBy)
		if err != nil {
			return err
		}

		err = output.Output(finalResults, format)
		if err != nil {
			return err
		}

		return nil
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
