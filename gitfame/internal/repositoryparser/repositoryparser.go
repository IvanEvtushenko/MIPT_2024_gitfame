package repositoryparser

import (
	"encoding/json"
	"fmt"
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

// The function maps file extensions to programming languages
func Parse(home, languages string) (map[string]struct{}, error) {
	whiteListExts := map[string]struct{}{}
	var err error

	if languages != "" {
		var langMapping []LanguageInfo
		langMapping, err = loadLanguages(home)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading language configuration: %v\n", err)
			return nil, err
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

	return whiteListExts, err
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

// The function returns all files existing in the repository at the specified commit
func GetGitFiles(repo, revision string) ([]string, error) {
	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", revision)
	cmd.Dir = repo
	output, err := cmd.Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting file list: %v\n", err)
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

// The function removes files that do not match whiteListExts and whiteListFilesTemplates, or that match blackListFilesTemplates
func FilterFiles(files []string, whiteListExts, whiteListFilesTemplates, blackListFilesTemplates map[string]struct{}) ([]string, error) {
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
				if ok, err := filepath.Match(pattern, file); ok {
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error matching filepath and curent file: %v\n", err)
						return nil, err
					}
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
				if ok, err := filepath.Match(pattern, file); ok {
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error matching filepath and curent file: %v\n", err)
						return nil, err
					}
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
	return filtered, nil
}
