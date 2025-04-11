package filesparser

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

type PairStrings struct {
	commit string
	file   string
}

type AuthorStats struct {
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Commits int    `json:"commits"`
	Files   int    `json:"files"`

	commitsMap map[string]struct{}
	filesMap   map[string]struct{}
}

type StatsMap map[string]*AuthorStats

// The function attributes file changes at the specified commit to authors/committers, returning a set of statistics per author/committer
func Parse(filteredFiles []string, root, revision string, useCommitter bool, orderBy string) ([]*AuthorStats, error) {
	globalStats := make(StatsMap)
	rememberCommitAndFile := make(map[PairStrings]string)
	commitNormalForm := exec.Command("git", "rev-parse", revision+"^{commit}")
	commitNormalForm.Dir = root
	rev, _ := commitNormalForm.Output()

	for _, file := range filteredFiles {
		fileStats := make(StatsMap)
		err := processFile(root, string(rev)[0:40], file, useCommitter, fileStats, rememberCommitAndFile)
		if err != nil {
			fmt.Printf("Error processing file %s: %v\n", file, err)
			return nil, err
		}
		mergeStats(globalStats, fileStats)
	}

	fmt.Fprintln(os.Stderr, "Sorting results...")
	var finalResults []*AuthorStats
	for _, s := range globalStats {
		finalResults = append(finalResults, s)
	}
	err := sortStats(finalResults, orderBy)
	if err != nil {
		return nil, err
	}

	return finalResults, nil
}

func updateStats(stats StatsMap, author, commit, file string, numLines int) {
	s, exists := stats[author]
	if !exists {
		s = &AuthorStats{
			Name:       author,
			commitsMap: make(map[string]struct{}),
			filesMap:   make(map[string]struct{}),
		}
		stats[author] = s
	}
	s.Lines += numLines
	s.commitsMap[commit] = struct{}{}
	s.filesMap[file] = struct{}{}

	s.Commits = len(s.commitsMap)
	s.Files = len(s.filesMap)
}

func processFile(root, revision, file string, useCommitter bool, stats StatsMap, superMagickMapa map[PairStrings]string) error {
	cmd1 := exec.Command("git", "show", revision+":"+file)
	cmd1.Dir = root
	out, err := cmd1.Output()
	if err != nil {
		println("You die.")
		println(root)
		return err
	}
	if string(out) == "" {
		cmd2 := exec.Command("git", "log", revision, "--format=%H\n%an\n%cn", "-n", "1", "--", file)
		cmd2.Dir = root
		out, err = cmd2.Output()
		if err != nil {
			fmt.Fprintf(os.Stderr, "YOU DIE!!! %s: %v\n", file, err)
			return err
		}

		line := string(out)[0 : len(string(out))-1]
		parts := strings.Split(line, "\n")
		if len(parts) != 3 {
			println()
			fmt.Fprintf(os.Stderr, "Не, ну, тут не просто умер, а застрелился из ружья %s: %s\n", file, line)
			return nil
		}

		commitHash, authorName, committerName := parts[0], parts[1], parts[2]

		author := authorName
		if useCommitter {
			author = committerName
		}

		updateStats(stats, author, commitHash, file, 0)
	} else {
		cmd3 := exec.Command("git", "blame", "--porcelain", revision, "--", file)
		cmd3.Dir = root
		blameOut, err := cmd3.Output()
		if err == io.EOF {
			println("YOU DIE!!!")
		}
		if err != nil {
			return err
		}

		lines := strings.Split(string(blameOut), "\n")
		i := 0
		for i < len(lines)-1 {
			line := strings.Split(lines[i], " ")
			commitHash := line[0]
			numStrings, _ := strconv.Atoi(line[3])
			author := ""
			if strings.HasPrefix(lines[i+1], "\t") {
				author = superMagickMapa[PairStrings{commit: commitHash, file: file}]
				updateStats(stats, author, commitHash, file, numStrings)
				i += numStrings * 2
				continue
			}
			if useCommitter {
				author = lines[i+5][10:]
				superMagickMapa[PairStrings{commit: commitHash, file: file}] = author
			} else {
				author = lines[i+1][7:]
				superMagickMapa[PairStrings{commit: commitHash, file: file}] = author
			}
			updateStats(stats, author, commitHash, file, numStrings)
			for !strings.HasPrefix(lines[i+1], "\t") {
				i += 1
			}
			i += numStrings * 2
		}
	}
	// svo goida pobeda
	return nil
}

func mergeStats(dest, src StatsMap) {
	for author, statsSrc := range src {
		if statsDest, ok := dest[author]; ok {
			statsDest.Lines += statsSrc.Lines
			for commit := range statsSrc.commitsMap {
				statsDest.commitsMap[commit] = struct{}{}
			}
			for file := range statsSrc.filesMap {
				statsDest.filesMap[file] = struct{}{}
			}
			statsDest.Commits = len(statsDest.commitsMap)
			statsDest.Files = len(statsDest.filesMap)
		} else {
			dest[author] = statsSrc
		}
	}
}

func sortStats(stats []*AuthorStats, orderBy string) error {
	var err error
	sort.Slice(stats, func(i, j int) bool {
		a, b := stats[i], stats[j]
		switch orderBy {
		case "commits":
			if a.Commits != b.Commits {
				return a.Commits > b.Commits
			}
			if a.Lines != b.Lines {
				return a.Lines > b.Lines
			}
			if a.Files != b.Files {
				return a.Files > b.Files
			}
		case "files":
			if a.Files != b.Files {
				return a.Files > b.Files
			}
			if a.Lines != b.Lines {
				return a.Lines > b.Lines
			}
			if a.Commits != b.Commits {
				return a.Commits > b.Commits
			}
		case "lines", "":
			if a.Lines != b.Lines {
				return a.Lines > b.Lines
			}
			if a.Commits != b.Commits {
				return a.Commits > b.Commits
			}
			if a.Files != b.Files {
				return a.Files > b.Files
			}
		default:
			err = fmt.Errorf("unknown sort order '%s'", orderBy)
			fmt.Fprintf(os.Stderr, "%v\n", err)
		}
		return a.Name < b.Name
	})
	return err
}
