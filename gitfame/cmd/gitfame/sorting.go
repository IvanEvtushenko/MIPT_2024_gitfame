package main

import (
	"fmt"
	"os"
	"sort"
)

func sortStats(stats []*AuthorStats, orderBy string) {
	sort.Slice(stats, func(i, j int) bool {
		a, b := stats[i], stats[j]
		switch orderBy {
		case "commits":
			if a.commits != b.commits {
				return a.commits > b.commits
			}
			if a.lines != b.lines {
				return a.lines > b.lines
			}
			if a.files != b.files {
				return a.files > b.files
			}
		case "files":
			if a.files != b.files {
				return a.files > b.files
			}
			if a.lines != b.lines {
				return a.lines > b.lines
			}
			if a.commits != b.commits {
				return a.commits > b.commits
			}
		case "lines", "": // по умолчанию сортировка по строкам ("lines")
			if a.lines != b.lines {
				return a.lines > b.lines
			}
			if a.commits != b.commits {
				return a.commits > b.commits
			}
			if a.files != b.files {
				return a.files > b.files
			}
		default:
			err := fmt.Errorf("unknown sort order '%s'", orderBy)
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
		return a.name < b.name
	})
}

func mergeStats(dest, src statsMap) {
	for author, statsSrc := range src {
		if statsDest, ok := dest[author]; ok {
			statsDest.lines += statsSrc.lines
			for commit := range statsSrc.commitsMap {
				statsDest.commitsMap[commit] = struct{}{}
			}
			for file := range statsSrc.filesMap {
				statsDest.filesMap[file] = struct{}{}
			}
			statsDest.commits = len(statsDest.commitsMap)
			statsDest.files = len(statsDest.filesMap)
		} else {
			dest[author] = statsSrc
		}
	}
}
