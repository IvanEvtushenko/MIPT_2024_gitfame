//go:build !solution

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type pair struct {
	commit string
	file   string
}

type AuthorStats struct {
	name    string
	lines   int
	commits int
	files   int

	commitsMap map[string]struct{}
	filesMap   map[string]struct{}
}

type statsMap map[string]*AuthorStats

func updateStats(stats statsMap, author, commit, file string, numLines int) {
	s, exists := stats[author]
	if !exists {
		s = &AuthorStats{
			name:       author,
			commitsMap: make(map[string]struct{}),
			filesMap:   make(map[string]struct{}),
		}
		stats[author] = s // так вроде правильнее, чем сразу создавать объект
	}
	s.lines += numLines
	s.commitsMap[commit] = struct{}{}
	s.filesMap[file] = struct{}{}

	s.commits = len(s.commitsMap)
	s.files = len(s.filesMap)
}

func processFile(root, revision, file string, useCommitter bool, stats statsMap, superMagickMapa map[pair]string) error {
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
			os.Exit(1)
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
				author = superMagickMapa[pair{commit: commitHash, file: file}]
				if author == "" {
					println("Dead")
					os.Exit(1)
				}
				updateStats(stats, author, commitHash, file, numStrings)
				i += numStrings * 2
				continue
			}
			if useCommitter {
				author = lines[i+5][10:]
				superMagickMapa[pair{commit: commitHash, file: file}] = author
			} else {
				author = lines[i+1][7:]
				superMagickMapa[pair{commit: commitHash, file: file}] = author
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
