//go:build !solution

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type LanguageInfo struct {
	LName string   `json:"name"`
	LType string   `json:"type"`
	Exts  []string `json:"extensions"`
}

func loadLanguages(home string) ([]LanguageInfo, error) {
	file, err := os.Open(home + "/gitfame/configs/language_extensions.json")
	if err != nil {
		println("Dead.1")
		return nil, err
	}
	defer file.Close()

	var load []LanguageInfo
	if err := json.NewDecoder(file).Decode(&load); err != nil {
		println("Dead.2")
		return nil, err
	}
	return load, nil
}

func makeNamesMap(load []LanguageInfo) map[string]LanguageInfo {
	namesMap := make(map[string]LanguageInfo)
	for _, info := range load {
		namesMap[strings.ToLower(info.LName)] = info
	}
	return namesMap
}

func getGitFiles(repo, revision string) ([]string, error) {
	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", revision)
	cmd.Dir = repo
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(output), "\n")
	var files []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, line)
		}
	}
	return files, nil
}

func filterFiles(files []string, whiteListExts, whiteListFilesTemplates, blackListFilesTemplates map[string]struct{}) []string {
	var filtered []string
	for _, file := range files {
		if len(whiteListExts) > 0 {
			ext := strings.ToLower(filepath.Ext(file))
			if _, ok := whiteListExts[ext]; !ok {
				continue
			}
		}
		if len(whiteListFilesTemplates) > 0 {
			matched := false
			for pattern := range whiteListFilesTemplates {
				if ok, _ := filepath.Match(pattern, file); ok {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if len(blackListFilesTemplates) > 0 {
			blacklisted := false
			for pattern := range blackListFilesTemplates {
				if ok, _ := filepath.Match(pattern, file); ok {
					blacklisted = true
					break
				}
			}
			if blacklisted {
				continue
			}
		}
		filtered = append(filtered, file)
	}
	return filtered
}
